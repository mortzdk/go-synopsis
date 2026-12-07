# Research Papers and References

This folder contains the original research papers for the algorithms implemented in this project.

## Frequency Estimation (Sketches)

### Count-Min Sketch
- **Paper**: [An Improved Data Stream Summary: The Count-Min Sketch and its Applications](http://dimacs.rutgers.edu/~graham/pubs/papers/cm-full.pdf)
- **Authors**: Graham Cormode and S. Muthukrishnan
- **Year**: 2005
- **Implementation**: `pkg/sketch/countmin/count_min_sketch.go`

### Count Sketch (Implemented as CountMedianSketch)
- **Paper**: [Finding frequent items in data streams](https://www.cs.princeton.edu/~moses/papers/frequent.pdf)
- **Authors**: Moses Charikar, Kevin Chen, and Martin Farach-Colton
- **Year**: 2002
- **Implementation**: `pkg/sketch/countmedian/count_median_sketch.go`
- **Note**: The specific depth formula used in this implementation is derived from Morten Houmøller Nygaard's Master's Thesis (2016).

## Heavy Hitters

### Lossy Counting
- **Paper**: [Approximate frequency counts over data streams](https://www.vldb.org/conf/2002/S10P03.pdf)
- **Authors**: Gurmeet Singh Manku and Rajeev Motwani
- **Year**: 2002
- **Implementation**: `pkg/heavyhitter/lossycounting/lossycounting.go`

### Randomized Group Testing
- **Paper**: [What's Hot and What's Not: Tracking Most Frequent Items over Data Streams](http://dimacs.rutgers.edu/~graham/pubs/papers/hotnot-pods.pdf)
- **Authors**: Graham Cormode and S. Muthukrishnan
- **Year**: 2005
- **Implementation**: `pkg/heavyhitter/grouptesting/grouptesting.go`
- **Note**: Tracks heavy hitters in turnstile streams using bitwise group testing.

### Hierarchical Heavy Hitters
- **Paper**: [Finding Hierarchical Heavy Hitters in Streaming Data](https://www.vldb.org/conf/2003/papers/S14P01.pdf)
- **Authors**: Graham Cormode, Flip Korn, S. Muthukrishnan, and Divesh Srivastava
- **Year**: 2003
- **Implementation**: `pkg/heavyhitter/hierarchical/hierarchical.go`

### Hierarchical Constant Heavy Hitters
- **Thesis Reference**: Jonas Nicolai Hovmand & Morten Houmøller Nygaard (Aarhus University, 2016)
- **Implementation**: `pkg/heavyhitter/hierarchical-constant/hierarchical_constant.go`

### Time lower bounds for nonadaptive turnstile streaming algorithms
- **Paper**: [Time lower bounds for nonadaptive turnstile streaming algorithms](https://arxiv.org/abs/1407.2151)
- **Authors**: Kasper Green Larsen, Jelani Nelson, and Huy L. Nguyễn
- **Year**: 2015
- **Local Copy**: `papers/1407.2151.pdf`
- **Note**: A variant of Hierarchical Heavy Hitters that uses a constant-sized sketch per level. Originally designed for binary trees ($k = 2$), Synopsis generalizes this algorithm to any branching factor $k \ge 2$ ($granularity \ge 1$) by scaling the counter width $w = \lceil \frac{2k}{\epsilon} \rceil$ and the individual leaf-level verification sketch failure probability $\delta' = \frac{\delta^2 \cdot \phi}{4 k^2}$ to maintain rigorous mathematical guarantees across arbitrary branching factors.

## Universal Hashing

### Carter-Wegman (Universal Hashing)
- **Paper**: [Universal Classes of Hash Functions](https://dl.acm.org/doi/10.1145/800135.804414)
- **Authors**: J. Lawrence Carter and Mark N. Wegman
- **Year**: 1979
- **Implementation**: `pkg/uhash/carterwegman/carter_wegman.go`

### Multiply-Shift Hashing
- **Paper**: [A Reliable Randomized Algorithm for the Closest-Pair Problem](https://math.mit.edu/~goemans/18434S06/dietzfelbinger.pdf)
- **Authors**: Martin Dietzfelbinger, Torben Hagerup, Jyrki Katajainen, and Martti Penttonen
- **Year**: 1997
- **Implementation**: `pkg/uhash/multiplyshift/multiply_shift.go`

### Tabulation Hashing
- **Paper**: [Tabulation-based 5-independent hashing](https://arxiv.org/abs/1011.5200)
- **Authors**: Mihai Pătrașcu and Mikkel Thorup
- **Year**: 2011
- **Implementation**: `pkg/uhash/tabulation/tabulation.go`
- **Note**: Provides 3-independence and is very fast when tables fit in L1 cache.

### CLHASH
- **Paper**: [Speeding up universal hashing using carry-less multiplication](https://arxiv.org/abs/1503.03465)
- **Authors**: Daniel Lemire and Owen Kaser
- **Year**: 2016
- **Implementation**: `pkg/uhash/clhash/clhash.go`
- **Note**: State-of-the-art universal hash using hardware acceleration (CLMUL). Includes pure Go fallback for portability.

### Zobrist Hashing
- **Paper**: [A New Hashing Method](https://dl.acm.org/doi/10.1145/321592.321596)
- **Authors**: Albert L. Zobrist
- **Year**: 1970
- **Implementation**: `pkg/uhash/zobrist/zobrist.go`
- **Note**: A form of tabulation hashing using larger (16-bit) chunks. Provides 3-independence.

### Poly1305 / PolyHash
- **Paper**: [The Poly1305-AES message-authentication code](https://cr.yp.to/mac/poly1305-20050329.pdf)
- **Authors**: Daniel J. Bernstein
- **Year**: 2005
- **Implementation**: `pkg/uhash/poly1305/poly1305.go`
- **Note**: Strong universal hashing based on polynomial evaluation in a prime field.

### PM+ (Polynomial Multiplication Plus)
- **Paper**: [Regular and almost universal hashing: an efficient implementation](https://arxiv.org/abs/1707.01452)
- **Authors**: Daniel Lemire, Dmytro Ivanchykhin, and Sergey Ignatchenko
- **Year**: 2017
- **Implementation**: `pkg/uhash/pmplus/pmplus.go`
- **Note**: Highly optimized for Mersenne prime 2^61-1.

## Bitmap Indexes

### Roaring Bitmaps
- **Paper**: [Consistently faster and smaller compressed bitmaps with Roaring](https://arxiv.org/abs/1603.06543)
- **Authors**: Daniel Lemire, Gregory Ssi-Yan-Kai, and Owen Kaser
- **Year**: 2016
- **Implementation**: `pkg/bitmap/roaring/roaring.go`

### WAH Bitmap (Word-Aligned Hybrid)
- **Paper**: [An Efficient Compression Scheme for Bitmap Indices](https://ieeexplore.ieee.org/document/1339893)
- **Authors**: Kesheng Wu, Ekow J. Otoo, and Arie Shoshani
- **Year**: 2004
- **Implementation**: `pkg/bitmap/wah/wah.go`

## Sampling Algorithms

### Reservoir Sampling in a Non-Streaming Environment
- **Paper**: [Reservoir Sampling in a Non-Streaming Environment](https://www.cs.au.dk/~gerth/madalgo/posters/16/pdf/kasper.pdf) (MADALGO research poster)
- **Authors**: Kasper Green Larsen, Morten Nygaard, and Kasper Eenberg
- **Institution**: Aarhus University / MADALGO (Center for Massive Data Algorithmics, Danish National Research Foundation)
- **Year**: 2016
- **Local Copy**: `papers/reservoir_sampling_non_streaming_poster.pdf`
- **Implementation**: `pkg/sampling/reservoir/rstree/rstree.go`
- **Note**: Investigates weighted reservoir sampling in the offline (non-streaming) setting, where all weights are known upfront. Proposes bucketing elements by weight (within a factor two per bucket), building a tree of per-bucket weight sums over the buckets, and sampling via tree descent with maximal-element rejection, compared experimentally against Algorithm U, the Alias method, and a binary-tree baseline.

## Theses

### Estimating Frequencies and Finding Heavy Hitters
- **Paper**: [Estimating Frequencies and Finding Heavy Hitters](https://cs.au.dk/~gerth/advising/thesis/jonas-nicolai-hovmand_morten-houmoeller-nygaard.pdf) (Master's Thesis, Computer Science)
- **Authors**: Jonas Nicolai Hovmand & Morten Houmøller Nygaard
- **Institution**: Aarhus University
- **Year**: 2016
- **Supervisors**: Gerth Stølting Brodal (main), Kasper Green Larsen (project)
- **Local Copy**: `papers/thesis.pdf`
- **Note**: This thesis provides the analytical foundation and experimental evaluation for several of the implementations in this repository.
