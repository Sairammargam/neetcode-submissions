func findJudge(n int, trust [][]int) int {
     trustedby := make([] int , n+1)
	 trusts := make([] int , n+1)
	for i:= 0 ; i< len(trust) ;i++{
		a := trust[i][0]
		b := trust[i][1]
		trusts[a]++
		trustedby[b]++
	}
	for i:=0;i<=n;i++{
		if trusts[i] == 0 && trustedby[i] == n-1{
			return i
		}
	}
	return -1
}
