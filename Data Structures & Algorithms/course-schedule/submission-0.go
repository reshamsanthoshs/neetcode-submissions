func canFinish(numCourses int, prerequisites [][]int) bool {
    preMap := make(map[int][]int)
	for i:=0 ; i < numCourses ; i ++ {
		preMap[i]=[]int{}
	}
	for _, prereq := range prerequisites {
		crs, prq := prereq[0], prereq[1]
		preMap[crs] = append(preMap[crs],prq)
	}

	seen := make(map[int]bool)
    var dfs func(c int)bool
	dfs = func(c int)bool{
		if seen[c]{
			return false
		}
		if len(preMap[c]) == 0{
			return true
		}
		seen[c] = true
		for _,pre := range preMap[c]{
			if !dfs(pre) {
				return false
			}
		}
		seen[c] = false
		preMap[c] = []int{}
		return true

	}
	for c:= 0 ; c < numCourses ; c ++ {
		if !dfs(c){
			return false
		}
	}
	return true
}
