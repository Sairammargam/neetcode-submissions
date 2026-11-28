class Solution {
    public int longestConsecutive(int[] nums) {
        
        Set<Integer> st = new HashSet<>();
        for(int num : nums)
            st.add(num);
        int count = 0;
        for(int num : st){
            if(!st.contains(num-1)){
                int current = num;
                int len  = 1;
                while(st.contains(current+1)){
                    current++;
                    len++;
                }
                count = Math.max(count,len);
            }
        }
        return count;
    }
}
