import os

os.environ["LOTUSMARKET_QUIET"] = "1"

from lotusmarket.portfolio import kelly_weights, top_n_by_score


def gen_noisy(n, drift, noise):
    out, px = [], 100.0
    for i in range(n):
        out.append(px)
        px = px * (1 + drift + noise) if i % 2 == 0 else px * (1 + drift) / (1 + noise)
    return out


def gen_series(n, drift):
    out, px = [], 100.0
    for _ in range(n):
        out.append(px)
        px *= 1 + drift
    return out


def test_kelly_favors_high_edge():
    hist = {
        "CALM": gen_noisy(200, 0.004, 0.005),
        "WILD": gen_noisy(200, 0.004, 0.030),
        "FLAT": gen_noisy(200, 0.0002, 0.010),
    }
    w = kelly_weights(hist, ["CALM", "WILD", "FLAT"])
    assert w["CALM"] >= w["WILD"]
    assert abs(sum(w.values()) - 1) < 1e-6


def test_kelly_cap_holds():
    picks = ["A", "B", "C", "D", "E"]
    hist = {p: gen_noisy(200, 0.001 * (i + 1), 0.01) for i, p in enumerate(picks)}
    w = kelly_weights(hist, picks, 90, 0.35)
    assert all(v <= 0.35 + 1e-9 for v in w.values())
    assert abs(sum(w.values()) - 1) < 1e-6


def test_kelly_equal_weight_when_no_edge():
    w = kelly_weights({"A": gen_series(200, -0.005), "B": gen_series(200, -0.003)}, ["A", "B"])
    assert w == {"A": 0.5, "B": 0.5}


def test_kelly_empty():
    assert kelly_weights({}, []) == {}


def test_top_n_by_score():
    s = {"AAA": 1, "BBB": 3, "CCC": 3, "DDD": 2}
    assert top_n_by_score(s, 2) == ["BBB", "CCC"]
    assert top_n_by_score(s, 10) == ["BBB", "CCC", "DDD", "AAA"]
    assert top_n_by_score(s, 0) == []
