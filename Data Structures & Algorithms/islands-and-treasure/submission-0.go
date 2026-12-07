func islandsAndTreasure(grid [][]int) {
    n, m := len(grid), len(grid[0])
	type Cell struct {
		row int
		col int
	}
	queue := []Cell{}
	for i:=0;i<n;i++{
		for j:=0;j<m;j++{
			if grid[i][j] == 0 {
                 queue = append(queue, Cell{i,j})
			}
		}
	}
	dirs := [][]int{
         {-1,0},
		 {1,0},
		 {0,-1},
		 {0,1},
	}
	//BFS 
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
        for _, dir := range dirs {
            newRow := current.row + dir[0]
            newCol := current.col + dir[1]
			if newRow < 0 || newRow >= n ||
                newCol < 0 || newCol >= m {
                continue
            }
			if grid[newRow][newCol] != 2147483647 {
                continue
            }
			grid[newRow][newCol] =
                grid[current.row][current.col] + 1
				  queue = append(queue, Cell{newRow, newCol})
        }

	}
}
