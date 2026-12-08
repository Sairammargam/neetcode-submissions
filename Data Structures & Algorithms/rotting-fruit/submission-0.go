func orangesRotting(grid [][]int) int {
     m := len(grid)
    n := len(grid[0])

    type Cell struct {
        row int
        col int 
	}
	queue := []Cell{}
    fresh := 0

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if grid[i][j] == 2 {
                queue = append(queue, Cell{i, j})
            } else if grid[i][j] == 1 {
                fresh++
            }
        }
    }
	if fresh == 0 {
        return 0
    }
	directions := [][]int{
        {-1, 0}, 
        {1, 0},  
        {0, -1}, 
        {0, 1},  
    }
	minutes := 0
	 for len(queue) > 0 {
        size := len(queue)
        rotted := false

        for i := 0; i < size; i++ {
            current := queue[0]
            queue = queue[1:]

            for _, dir := range directions {
                newRow := current.row + dir[0]
                newCol := current.col + dir[1]

                if newRow < 0 || newRow >= m ||
                    newCol < 0 || newCol >= n {
                    continue
                }
                if grid[newRow][newCol] != 1 {
                    continue
                }
                grid[newRow][newCol] = 2
                fresh--
                queue = append(queue, Cell{newRow, newCol})
                rotted = true
            }
        }
        if rotted {
            minutes++
        }
    }
	if fresh > 0 {
        return -1
    }

    return minutes

}
