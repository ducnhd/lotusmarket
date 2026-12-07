"""Significance tests for strategy claims.

A sign-flip permutation p-value, a block-bootstrap confidence interval, a
concentration check that asks whether the whole edge lives in a handful of
days, and a small OLS solver.
"""

from __future__ import annotations

from typing import Optional, Sequence, Tuple

import numpy as np


def _rng(rng: Optional[np.random.Generator | int]) -> np.random.Generator:
    if isinstance(rng, np.random.Generator):
        return rng
    return np.random.default_rng(rng)


def mean(xs: Sequence[float]) -> float:
    """Mean that returns 0 (not NaN) for an empty input."""
    a = np.asarray(xs, dtype=float)
    return float(a.mean()) if a.size else 0.0


def std_dev(xs: Sequence[float]) -> float:
    """Sample standard deviation; 0 for fewer than two values."""
    a = np.asarray(xs, dtype=float)
    return float(a.std(ddof=1)) if a.size >= 2 else 0.0


def sign_flip_p_value(
    xs: Sequence[float], iters: int = 2000, rng: Optional[np.random.Generator | int] = None
) -> float:
    """One-sided test of H0: mean(xs) = 0 by randomly flipping each sign.

    Returns P(permuted mean >= actual mean), with the +1 correction so the
    p-value is never exactly 0.
    """
    a = np.asarray(xs, dtype=float)
    if a.size == 0:
        return 1.0
    g = _rng(rng)
    actual = a.mean()
    signs = g.choice(np.array([-1.0, 1.0]), size=(iters, a.size))
    hits = int(((signs * a).mean(axis=1) >= actual).sum())
    return (hits + 1) / (iters + 1)


def block_bootstrap_ci(
    xs: Sequence[float],
    block_len: int = 20,
    iters: int = 2000,
    rng: Optional[np.random.Generator | int] = None,
) -> Tuple[float, float]:
    """95% interval of the annualised (x252) mean by moving-block bootstrap.

    Blocks keep short-range autocorrelation that an i.i.d. bootstrap would
    destroy. Returns (0, 0) when the series is not longer than one block.
    """
    a = np.asarray(xs, dtype=float)
    n = a.size
    if n <= block_len or iters <= 0:
        return 0.0, 0.0
    g = _rng(rng)
    n_blocks = -(-n // block_len)
    starts = g.integers(0, n - block_len + 1, size=(iters, n_blocks))
    idx = (starts[:, :, None] + np.arange(block_len)).reshape(iters, -1)[:, :n]
    out = np.sort(252.0 * a[idx].mean(axis=1))
    return float(out[int(0.025 * iters)]), float(out[int(0.975 * iters)])


def top_day_share(xs: Sequence[float], k: int) -> float:
    """Fraction of total return contributed by the k best days.

    Above 0.5 the edge is a few lucky sessions, not a strategy. A non-positive
    total or k returns 1, so a losing strategy fails a ``share < 0.5`` gate
    instead of reading as well diversified.
    """
    a = np.asarray(xs, dtype=float)
    total = a.sum()
    if a.size == 0 or total <= 0 or k <= 0:
        return 1.0
    return float(np.sort(a)[::-1][:k].sum() / total)


def ols(x: Sequence[Sequence[float]], y: Sequence[float]) -> Optional[np.ndarray]:
    """Solve y = Xb by least squares for a handful of predictors.

    Returns None when the shapes do not match, there are no more rows than
    predictors, or X'X is singular.
    """
    X = np.asarray(x, dtype=float)
    Y = np.asarray(y, dtype=float)
    if X.ndim != 2 or X.shape[0] == 0 or X.shape[0] != Y.shape[0] or X.shape[0] <= X.shape[1]:
        return None
    xtx = X.T @ X
    if np.linalg.matrix_rank(xtx) < xtx.shape[0]:
        return None
    return np.linalg.solve(xtx, X.T @ Y)
