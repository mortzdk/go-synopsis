# ExactWalkers Subset Sampling

Exact weighted random sampling without replacement (WRSwR) using Walker's Alias method and rejection sampling. It uses a highly optimized bitvector to keep track of previously sampled items and reject duplicates. This provides extremely fast $O(1)$ draws but performance may degrade if $k$ approaches $N$ due to high rejection rates.
