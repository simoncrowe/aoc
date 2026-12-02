import pytest

import day_02

@pytest.mark.parametrize(
    "num", [11, 22, 111, 999, 1010, 1188511885, 222222, 446446, 38593859,
            565656, 824824824, 2121212121]
)
def test_comprises_same_sequence(num):
    assert day_02.comprises_same_sequence(num)
