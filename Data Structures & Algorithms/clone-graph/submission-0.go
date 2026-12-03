/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */

func cloneGraph(node *Node) *Node {
     if node == nil {
		return nil 
	 }
	 visited := make( map[*Node]*Node)
	 var dfs func(curr *Node) *Node
	 dfs = func(curr *Node) *Node{
              if curr == nil{
				return nil
			  }
			  if clone, exists := visited[curr]; exists{
				return clone
			  }
			   clone := &Node{
                Val:       curr.Val,
                Neighbors: []*Node{},
              }
			  visited[curr] = clone
			  for _, neighbor := range curr.Neighbors {
            clone.Neighbors = append(
                clone.Neighbors,
                dfs(neighbor),
            )
        }
		return clone
	 }
	  return dfs(node)
}
