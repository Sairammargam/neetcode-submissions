func isAlienSorted(words []string, order string) bool {
      rank := make([]int , 26)
	  for i:= 0;i< len(order);i++{
           rank[order[i] -'a'] = i 
	  }
	  for i:=0 ;i<len(words)-1;i++{
		w1 := words[i]
		w2 := words[i+1]
        minLen := len(w1)
		if(len(w2) < minLen){
			minLen = len(w2)
		}
		for j:=0 ;j<minLen;j++{
			if w1[j] != w2[j]{
				if rank[w1[j]-'a'] > rank[w2[j] - 'a']{
					 return false
				}
				break;
			}
		}
		if len(w1) > len(w2) && w1[:minLen] == w2[:minLen]{
			return false;
		}

	  }
    return true
}
