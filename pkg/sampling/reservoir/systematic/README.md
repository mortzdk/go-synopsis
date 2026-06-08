# Systematic Sampling with PPS and Certainty Units

Systematic Stratified Sampling with Probability Proportional to Size (PPS) and Certainty Unit Extraction is a classic survey sampling technique used to draw a fixed-size sample of size $k$ without replacement from a finite population with unequal probabilities.

## Theoretical Foundation

- **Original Foundation**: **William G. Madow (1949)**, *"On the Theory of Systematic Sampling, II"* (Annals of Mathematical Statistics).
- **Rao-Hartley-Cochran PPS / Hartley-Rao (1962)**: *"Sampling with Probability Proportional to Size without Replacement"* (Journal of the Royal Statistical Society).
- **Core Principle**:
  - **Probability Proportional to Size (PPS)**: Elements are sampled systematically across a cumulative sum interval with a step size of $\text{step} = \frac{\sum w_i}{k}$. This gives each element a selection probability proportional to its weight $w_i$.
  - **Certainty Unit Extraction**: If an element's weight $w_i$ is so large that it equals or exceeds the sampling threshold ($w_i \ge \frac{\sum w_i}{k}$), it would mathematically be selected more than once or with a probability $\ge 1.0$. 
  - To prevent duplicates and maintain correct statistical probabilities, these units are extracted as **"Certainty Units"** and automatically added to the sample.
  - The remaining sample size $k$ and sum of weights are updated, and the threshold is recalculated recursively until no more certainty units exist. A standard systematic pass is then executed on the remaining elements.
- **Complexity**:
  - **Time Complexity**: $O(n)$ expected time (dominated by filtering and cumulative sum traversal).
  - **Space Complexity**: $O(n)$ auxiliary space.

## Go Implementation Details

Our Go implementation ([systematic.go](systematic.go)) implements the recursive certainty unit extraction loop, automatically extracting certainty units first, performing the systematic selection, and finally shuffling the resulting slice to ensure uniformity in the return order.
