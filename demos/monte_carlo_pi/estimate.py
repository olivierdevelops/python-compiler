# The Monte Carlo estimate of pi: four times the fraction of samples that fell
# inside the quarter circle.

def pi_estimate(inside: int, total: int) -> float:
    return 4.0 * inside / total
