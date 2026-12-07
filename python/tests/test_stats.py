import os

os.environ["LOTUSMARKET_QUIET"] = "1"

import numpy as np

from lotusmarket.stats import (
    block_bootstrap_ci,
    mean,
    ols,
    sign_flip_p_value,
    std_dev,
    top_day_share,
)


def test_mean_and_std():
    assert mean([1, 2, 3, 4]) == 2.5
    assert mean([]) == 0
    assert std_dev([5]) == 0
    assert abs(std_dev([1, 2, 3, 4]) - 1.2909944487) < 1e-9


def test_sign_flip_noise_not_significant():
    # Together with the signal test, rules out a constant p-value.
    xs = np.random.default_rng(1).normal(size=500)
    assert sign_flip_p_value(xs, 2000, rng=1) >= 0.2


def test_sign_flip_signal_significant():
    xs = 1.0 + 0.1 * np.random.default_rng(2).normal(size=500)
    assert sign_flip_p_value(xs, 2000, rng=2) <= 0.01


def test_sign_flip_empty():
    assert sign_flip_p_value([], 100) == 1.0


def test_top_day_share():
    assert abs(top_day_share([10] + [1] * 10, 1) - 0.5) < 1e-9
    assert top_day_share([-1, -2], 1) == 1.0
    assert top_day_share([1, 2], 0) == 1.0


def test_block_bootstrap_brackets_mean():
    xs = 0.001 + 0.0005 * np.random.default_rng(3).normal(size=500)
    lo, hi = block_bootstrap_ci(xs, 20, 2000, rng=3)
    assert lo <= 252 * 0.001 <= hi
    assert hi - lo < 0.10


def test_block_bootstrap_short_series():
    assert block_bootstrap_ci([0.1] * 5, 20, 100) == (0.0, 0.0)


def test_ols_recovers_coefficients():
    rng = np.random.default_rng(4)
    x = np.column_stack([np.ones(200), rng.normal(size=200)])
    y = 0.5 + 2.0 * x[:, 1]
    b = ols(x, y)
    assert b is not None and np.allclose(b, [0.5, 2.0])


def test_ols_rejects_bad_input():
    assert ols([[1, 2]], [1]) is None  # not more rows than predictors
    assert ols([[1, 1], [2, 2], [3, 3]], [1, 2, 3]) is None  # collinear
