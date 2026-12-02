import itertools

with open("input/02-test.txt") as fileobj:
    test_input_text = fileobj.read()


with open("input/02.txt") as fileobj:
    input_text = fileobj.read()


def iter_range_numbers(text):
    for pair in text.strip().split(","):
        a, b = pair.split("-")
        yield from range(int(a), int(b) + 1)


def comprises_same_sequence_twice(num: int) -> bool:
    if num < 10:
        return False

    digits = str(num)
    size = len(digits) // 2
    return digits[:size] == digits[size:]


answer_test_p1 = sum(num for num in iter_range_numbers(test_input_text)
                     if comprises_same_sequence_twice(num))

print(f"Part 1 test solution: {answer_test_p1}")

answer_p1 = sum(num for num in iter_range_numbers(input_text)
                if comprises_same_sequence_twice(num))
print(f"Part 1 solution: {answer_p1}")


def comprises_same_sequence(num: int) -> bool:
    digits = str(num)
    
    if len(digits) < 2:
        return False

    half = len(digits) // 2
    for chunk in range(1, half + 1):
        if len(set(itertools.batched(digits, chunk))) == 1:
            return True
    
    return False


answer_test_p2 = sum(num for num in iter_range_numbers(test_input_text)
                     if comprises_same_sequence(num))
print(f"Part 2 test solution: {answer_test_p2}")


answer_p2 = sum(num for num in iter_range_numbers(input_text)
                if comprises_same_sequence(num))
print(f"Part 2 solution: {answer_p2}")
