func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	groupId := m
	for i := 0; i < n; i++ {
		if group[i] == -1 {
			group[i] = groupId
			groupId++
		}
	}

	itemGraph := make([][]int, n)
	itemIndegree := make([]int, n)

	groupGraph := make([][]int, groupId)
	groupIndegree := make([]int, groupId)

	for curr := 0; curr < n; curr++ {
		for _, prev := range beforeItems[curr] {
			itemGraph[prev] = append(itemGraph[prev], curr)
			itemIndegree[curr]++

			if group[prev] != group[curr] {
				groupGraph[group[prev]] = append(groupGraph[group[prev]], group[curr])
				groupIndegree[group[curr]]++
			}
		}
	}

	itemOrder := topoSort(itemGraph, itemIndegree)
	groupOrder := topoSort(groupGraph, groupIndegree)

	if len(itemOrder) == 0 || len(groupOrder) == 0 {
		return []int{}
	}

	orderedGroups := make([][]int, groupId)
	for _, item := range itemOrder {
		orderedGroups[group[item]] = append(orderedGroups[group[item]], item)
	}

	ans := make([]int, 0, n)
	for _, grp := range groupOrder {
		ans = append(ans, orderedGroups[grp]...)
	}

	return ans
}

func topoSort(graph [][]int, indegree []int) []int {
	queue := []int{}
	for i, deg := range indegree {
		if deg == 0 {
			queue = append(queue, i)
		}
	}

	visited := make([]int, 0, len(graph))
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		visited = append(visited, curr)

		for _, next := range graph[curr] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(visited) == len(graph) {
		return visited
	}
	return nil
}
