func pacificAtlantic(heights [][]int) [][]int {
      rows := len(heights)
	  cols := len(heights[0])

	pacific := make([][] bool , rows)
	atlantic := make([][] bool , rows)

	for i := 0; i < rows; i++ {
        pacific[i] = make([]bool, cols)
        atlantic[i] = make([]bool, cols)
    }
	directions := [][] int{
		{-1,0},
		{1,0},
		{0,-1},
		{0,1},
	}
   var dfs func(r,c int , visited [][] bool)
   dfs = func(r,c int , visited [][] bool){
	visited[r][c] = true
	for _,dir := range directions{
		nr := r+dir[0]
		nc := c+dir[1]
		if  nr >= rows || nr <0 || nc >= cols || nc <0 {
			continue
		}
		if visited[nr][nc]{
			continue
		}
		   
		if(heights[nr][nc] >= heights[r][c]){
			dfs(nr,nc,visited)
		}	
	 }
   }
   for r:= 0;r<rows;r++{
	  dfs(r,0,pacific)
   }
   for c:=0;c<cols;c++{
	dfs(0,c,pacific)
   }
   for c:= 0 ;c<cols;c++{
	dfs(rows-1,c,atlantic)
   }
   for r:=0;r<rows;r++{
	dfs(r,cols-1,atlantic)
   }
   result := [][] int {}
   for r:=0;r<rows ;r++{
	for c:= 0;c<cols ; c++{
		if pacific[r][c] && atlantic[r][c]{
			result = append(result, []int {r,c})
		  }
    	}
   }
   return result
}

