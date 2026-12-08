# Algorithm L

Li's Algorithm L for reservoir sampling. It improves upon Algorithm R by generating the number of items to skip before the next insertion, significantly reducing the number of random numbers needed.

The algorithm maintains a running parameter `W` that must shrink multiplicatively, `W := W * exp(log(U)/k)`, on every replacement - never redrawn from scratch - since this monotonic decay is what makes skip distances grow with the stream length `n`.
