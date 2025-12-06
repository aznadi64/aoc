from math import prod

lines = open("2025/06/input").read().splitlines()
ops = lines[-1].split()


def calc(op, nums):
    return prod(nums) if op == "*" else sum(nums)


def part1():
    rows = [[int(num) for num in line.split()] for line in lines[:-1]]
    ans = sum(calc(op, nums) for op, nums in zip(ops, zip(*rows)))
    print(ans)


def part2():
    cols = ["".join(col).strip() for col in zip(*lines[:-1])]
    problems = [[]]
    for col in cols:
        if col == "":
            problems.append([])
            continue
        problems[-1].append(int(col))

    ans = sum(calc(op, nums) for op, nums in zip(ops, problems))
    print(ans)


part1()  # 6299564383938
part2()  # 11950004808442
