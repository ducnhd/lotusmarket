import os

os.environ["LOTUSMARKET_QUIET"] = "1"

import pytest

from lotusmarket.market import breadth_fraction, breadth_signal, seasonal_months


def test_seasonal_months_strongest():
    hist = {3: [0.08, 0.06, 0.09], 5: [0.01, -0.01, 0.02], 7: [-0.05, -0.07, -0.04], 11: [0.03, 0.04, 0.02]}
    assert seasonal_months(hist, 2, 3) == [3, 11]


def test_seasonal_months_needs_enough_years():
    assert seasonal_months({3: [0.20], 6: [0.02, 0.03, 0.01]}, 2, 3) == [6]


def test_seasonal_months_ignores_losers():
    assert seasonal_months({2: [-0.01, -0.02, -0.03], 9: [-0.04, -0.05, -0.06]}, 2, 3) == []


@pytest.mark.parametrize(
    "returns,threshold,want",
    [
        ([0.069, 0.068, 0.061, 0.067, 0.066], 0.05, 1.0),
        ([0.001, -0.004, 0.002], 0.05, 0.0),
        ([0.069, 0.001, -0.002, 0.004], 0.05, 0.25),
        ([0.05, 0.049], 0.05, 0.5),
        ([], 0.05, 0.0),
    ],
)
def test_breadth_fraction(returns, threshold, want):
    assert breadth_fraction(returns, threshold) == want


@pytest.mark.parametrize(
    "up,members,min_members,min_fraction,want",
    [
        (0.80, 10, 5, 0.60, True),
        (1.00, 2, 5, 0.60, False),
        (0.40, 10, 5, 0.60, False),
        (0.60, 5, 5, 0.60, True),
    ],
)
def test_breadth_signal(up, members, min_members, min_fraction, want):
    assert breadth_signal(up, members, min_members, min_fraction) is want
