func maxAreaOfIsland(grid [][]int) int {
    n,m,area := len(grid), len(grid[0]),0
	maxArea:=0
	for i:=0;i<n;i++{
		for j:=0;j<m;j++{
			if (grid[i][j] == 1){
				area = dfs(grid,i,j)
				if(area>maxArea){
					maxArea = area
				}
			}
		}	
	}
	return maxArea
}
    func dfs(grid [][] int , i,j int) int {
		if( i<0 || j<0 || i>=len(grid) || j >=len(grid[0]) || grid[i][j]==0){
			return 0
		}
		grid[i][j] = 0
		area := 1
		area += dfs(grid,i+1,j)
		area += dfs(grid,i-1,j)
		area += dfs(grid,i,j+1)
		area += dfs(grid,i,j-1)
		return area
	}

