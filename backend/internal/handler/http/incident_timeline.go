package http

import (
	"context"
	"sort"
	"time"

	"lumipluse-backend/internal/model"
)

// 时间线区间优先级：维护 > 故障 > 降级 > 正常。
// 同一时刻同一服务既在维护又受事件影响时，按维护（计划内）展示。
const (
	timelineRankOperational = 0
	timelineRankDegraded    = 2
	timelineRankOutage      = 3
	timelineRankMaintenance = 4
)

type timelineSpan struct {
	start time.Time
	end   time.Time
	rank  int
}

// mergeEventSpans 对同一服务的事件区间求并集：重叠或首尾相接的区间合并为
// 一个连续区间，并取该区间内最高的影响等级，保证合并多个子事件后同一服务
// 不会出现多段相邻的异常区间。
func mergeEventSpans(spans []timelineSpan) []timelineSpan {
	if len(spans) < 2 {
		return spans
	}
	sorted := append([]timelineSpan(nil), spans...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].start.Equal(sorted[j].start) {
			return sorted[i].rank > sorted[j].rank
		}
		return sorted[i].start.Before(sorted[j].start)
	})
	merged := make([]timelineSpan, 0, len(sorted))
	for _, sp := range sorted {
		if n := len(merged); n > 0 && !sp.start.After(merged[n-1].end) {
			if sp.end.After(merged[n-1].end) {
				merged[n-1].end = sp.end
			}
			if sp.rank > merged[n-1].rank {
				merged[n-1].rank = sp.rank
			}
			continue
		}
		merged = append(merged, sp)
	}
	return merged
}

func timelineStatusByRank(rank int) string {
	switch rank {
	case timelineRankMaintenance:
		return "maintenance"
	case timelineRankOutage:
		return "outage"
	case timelineRankDegraded:
		return "degraded"
	default:
		return "operational"
	}
}

func timelineRankByImpact(impact string) int {
	if impact == "critical" {
		return timelineRankOutage
	}
	return timelineRankDegraded
}

func parseIncidentTimePtr(s *string) (time.Time, bool) {
	if s == nil || *s == "" {
		return time.Time{}, false
	}
	return parseFeedTime(*s)
}

// incidentNodeEnd 返回事件节点的结束时间：已解决事件优先用 resolved_at，
// 缺失时退回 updated_at；尚未解决的事件若带合法的 resolved_at 也使用，
// 否则返回 false 由调用方按主事件结束时间/当前时间兜底。
func incidentNodeEnd(node *model.Incident, now time.Time) (time.Time, bool) {
	if node == nil {
		return time.Time{}, false
	}
	if node.Status == "resolved" {
		if t, ok := parseIncidentTimePtr(node.ResolvedAt); ok {
			return t, true
		}
		return parseFeedTime(node.UpdatedAt)
	}
	if t, ok := parseIncidentTimePtr(node.ResolvedAt); ok && !t.After(now) {
		return t, true
	}
	return time.Time{}, false
}

// buildServiceTimelines 为事件详情构造每个受影响服务的状态时间线。
//
// 时间范围取事件起止时间（未解决事件到当前时刻），并扩展到合并树中所有节点的
// 最早开始/最晚结束；每个服务只在自己的主事件区间内着色（节点 service_id），
// 不从合并后的 affected_services 反推，否则被合并的其它服务会被错误地涂满
// 整个主事件周期。同一服务在合并树里出现多段事件时，区间会在这里合并去重；
// 事件期间落在维护窗口内的时段优先标记为 maintenance。
func (h *Handler) buildServiceTimelines(ctx context.Context, root *model.Incident) []*model.ServiceTimeline {
	if root == nil {
		return nil
	}

	now := time.Now()
	rootStart, ok := parseFeedTime(root.CreatedAt)
	if !ok {
		rootStart = now
	}
	rootEnd := now
	if t, ok := incidentNodeEnd(root, now); ok {
		rootEnd = t
	}
	if rootEnd.Before(rootStart) {
		rootEnd = rootStart
	}
	// 刚创建的事件起止可能落在同一秒：至少保留 1 秒，前端才能渲染出可见色条。
	if !rootEnd.After(rootStart) {
		rootEnd = rootStart.Add(time.Second)
	}

	// 收集事件树（主事件 + 所有后代）。限制层数与 visited，避免脏数据成环。
	nodes := []*model.Incident{root}
	seen := map[int64]bool{root.ID: true}
	frontier := []*model.Incident{root}
	for depth := 0; depth < 8 && len(frontier) > 0; depth++ {
		var next []*model.Incident
		for _, node := range frontier {
			children, err := h.Repo.ListChildIncidents(ctx, node.ID)
			if err != nil {
				continue
			}
			for _, child := range children {
				if seen[child.ID] {
					continue
				}
				seen[child.ID] = true
				nodes = append(nodes, child)
				next = append(next, child)
			}
		}
		frontier = next
	}

	// 合并事件：把时间线范围扩展到整棵事件树的最小开始 / 最大结束，
	// 这样合入更早或更晚的已解决事件后，其区间不会被主事件原范围裁掉。
	for _, node := range nodes {
		if t, ok := parseFeedTime(node.CreatedAt); ok && t.Before(rootStart) {
			rootStart = t
		}
		if t, ok := incidentNodeEnd(node, now); ok && t.After(rootEnd) {
			if root.Status == "resolved" || !t.After(now) {
				rootEnd = t
			}
		}
	}
	if rootEnd.Before(rootStart) {
		rootEnd = rootStart
	}
	if !rootEnd.After(rootStart) {
		rootEnd = rootStart.Add(time.Second)
	}

	// 受影响服务及展示顺序：主服务、affected_services、子事件涉及的服务。
	serviceOrder := make([]int64, 0)
	serviceSet := make(map[int64]bool)
	addService := func(id int64) {
		if id <= 0 || serviceSet[id] {
			return
		}
		serviceSet[id] = true
		serviceOrder = append(serviceOrder, id)
	}
	addService(root.ServiceID)
	for _, id := range parseAffectedServices(root.AffectedServices) {
		addService(id)
	}
	for _, node := range nodes {
		addService(node.ServiceID)
		for _, id := range parseAffectedServices(node.AffectedServices) {
			addService(id)
		}
	}
	if len(serviceOrder) == 0 {
		return nil
	}

	spansByService := make(map[int64][]timelineSpan)

	// 每个事件节点只给它的主服务（service_id）贡献区间。
	for _, node := range nodes {
		if node.ServiceID <= 0 || !serviceSet[node.ServiceID] {
			continue
		}
		start, ok := parseFeedTime(node.CreatedAt)
		if !ok {
			continue
		}
		end := rootEnd
		if t, ok := incidentNodeEnd(node, now); ok {
			end = t
		}
		if start.Before(rootStart) {
			start = rootStart
		}
		if end.After(rootEnd) {
			end = rootEnd
		}
		if end.Before(start) {
			continue
		}
		if !end.After(start) {
			end = start.Add(time.Second)
			if end.After(rootEnd) {
				end = rootEnd
			}
		}
		if !end.After(start) {
			continue
		}
		spansByService[node.ServiceID] = append(spansByService[node.ServiceID], timelineSpan{
			start: start,
			end:   end,
			rank:  timelineRankByImpact(node.Impact),
		})
	}

	// 同一服务的多个事件区间先求并集再叠加维护窗口，避免合并子事件后
	// 同一段异常时间被不同影响等级拆成多条相邻分段。
	for sid, spans := range spansByService {
		spansByService[sid] = mergeEventSpans(spans)
	}

	// 维护窗口：只对受该维护影响的服务着色，并裁剪到事件时间范围内。
	if maints, err := h.Repo.ListMaintenances(ctx); err == nil {
		for _, m := range maints {
			if m == nil || m.Status == "cancelled" {
				continue
			}
			start, okStart := parseFeedTime(m.ScheduledStart)
			end, okEnd := parseFeedTime(m.ScheduledEnd)
			if !okStart || !okEnd || !end.After(start) {
				continue
			}
			if start.Before(rootStart) {
				start = rootStart
			}
			if end.After(rootEnd) {
				end = rootEnd
			}
			if !end.After(start) {
				continue
			}
			for _, sid := range parseAffectedServices(m.AffectedServices) {
				if !serviceSet[sid] {
					continue
				}
				spansByService[sid] = append(spansByService[sid], timelineSpan{
					start: start,
					end:   end,
					rank:  timelineRankMaintenance,
				})
			}
		}
	}

	// 服务名一次性取回，避免逐个查库。
	serviceNames := make(map[int64]string)
	if services, err := h.Repo.ListServices(ctx); err == nil {
		for _, svc := range services {
			if svc != nil {
				serviceNames[svc.ID] = svc.Name
			}
		}
	}

	result := make([]*model.ServiceTimeline, 0, len(serviceOrder))
	for _, sid := range serviceOrder {
		spans := spansByService[sid]
		if len(spans) == 0 {
			// 历史数据里 affected_services 声明了服务却没有对应子事件时，
			// 兜底按主事件区间与影响等级着色，避免整条时间线变成正常。
			spans = append(spans, timelineSpan{
				start: rootStart,
				end:   rootEnd,
				rank:  timelineRankByImpact(root.Impact),
			})
		}

		// 所有区间端点排序去重后逐段取最高优先级，自然完成重叠区间合并。
		points := []time.Time{rootStart, rootEnd}
		for _, sp := range spans {
			if sp.start.After(rootStart) && sp.start.Before(rootEnd) {
				points = append(points, sp.start)
			}
			if sp.end.After(rootStart) && sp.end.Before(rootEnd) {
				points = append(points, sp.end)
			}
		}
		sort.Slice(points, func(i, j int) bool { return points[i].Before(points[j]) })
		unique := points[:0]
		for _, p := range points {
			if len(unique) == 0 || !unique[len(unique)-1].Equal(p) {
				unique = append(unique, p)
			}
		}

		segments := make([]*model.TimelineSegment, 0, len(unique))
		for i := 0; i+1 < len(unique); i++ {
			a, b := unique[i], unique[i+1]
			if !b.After(a) {
				continue
			}
			rank := timelineRankOperational
			for _, sp := range spans {
				if !a.Before(sp.start) && a.Before(sp.end) && sp.rank > rank {
					rank = sp.rank
				}
			}
			status := timelineStatusByRank(rank)
			if n := len(segments); n > 0 && segments[n-1].Status == status {
				segments[n-1].End = b.UTC().Format(time.RFC3339)
				continue
			}
			segments = append(segments, &model.TimelineSegment{
				Start:  a.UTC().Format(time.RFC3339),
				End:    b.UTC().Format(time.RFC3339),
				Status: status,
			})
		}

		result = append(result, &model.ServiceTimeline{
			ServiceID:   sid,
			ServiceName: serviceNames[sid],
			Start:       rootStart.UTC().Format(time.RFC3339),
			End:         rootEnd.UTC().Format(time.RFC3339),
			Segments:    segments,
		})
	}
	return result
}
