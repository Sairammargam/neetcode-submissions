func islandPerimeter(grid [][]int) int {
    rows , cols := len(grid), len(grid[0])
	peri := 0
	for i:=0;i<rows;i++ {
		for j:=0;j<cols;j++{
			if grid[i][j] == 1{
				peri+=4
			   if (j+1 < cols && grid[i][j + 1] == 1){
				     peri-=2
			   }
			   if(i+1 < rows && grid[i+1][j] == 1){
				  peri-=2
			   }
			}

		}
	}
	return peri 
}
