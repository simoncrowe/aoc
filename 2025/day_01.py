with open("input/01-test.txt") as fileobj:
    test_input_text = fileobj.read()

with open("input/01.txt") as fileobj:
    input_text = fileobj.read()


def iter_turns(text):
    for line in text.split():
        num = int(line[1:])
        direction = -1 if line[0] == "L" else 1
        yield num, direction


def iter_end_positions(text):
    dial = 50
    for num, direction in iter_turns(text):
        dial += num * direction
        yield dial


answer_test_p1 = sum(1 for pos in iter_end_positions(test_input_text)
                     if pos % 100 == 0) 
print(f"Part 1 test solution: {answer_test_p1}")

answer_p1 = sum(1 for pos in iter_end_positions(input_text) if pos % 100 == 0) 
print(f"Part 1 solution: {answer_p1}")


def iter_all_positions(text):
    dial = 50
    for num, direction in iter_turns(text):
        for _ in range(num):
            dial += direction
            yield dial


answer_test_p2 = sum(1 for pos in iter_all_positions(test_input_text) 
                     if pos % 100 == 0)
print(f"Part 2 test solution: {answer_test_p2}")

answer_p2 = sum(1 for pos in iter_all_positions(input_text)
                if pos % 100 == 0)
print(f"Part 2 solution: {answer_p2}")
