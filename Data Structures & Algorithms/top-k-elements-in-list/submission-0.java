class Solution {
    public int[] topKFrequent(int[] nums, int k) {
        Map<Integer,Integer> mp = new HashMap<>();
        for(int num : nums){
            mp.put(num,mp.getOrDefault(num,0)+1);
        }
        PriorityQueue<Integer> pq = new PriorityQueue((a,b) -> mp.get(a)-mp.get(b));
        for(int key : mp.keySet()){
                pq.offer(key);
                if (pq.size() > k )
                     pq.poll();
        }
         int[] res = new int[k];
        for (int i = k - 1; i >= 0; i--) {
            res[i] = pq.poll();
        }
      return res;
    }
}
