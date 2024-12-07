Equation :: struct {
    test: int;
    nums: [..]int;
}

equations : [..]Equation;

parse :: () {
    lines := split(trim(read_entire_file("input")), "\n");
    array_reserve(*equations, lines.count);
    for lines {
        parts := split(it, ": ");
        eq: Equation;
        eq.test = string_to_int(parts[0]);
        nums := split(parts[1], " ");
        array_reserve(*eq.nums, nums.count);
        for nums {
            array_add(*eq.nums, string_to_int(it));
        }
        array_add(*equations, eq);
    }
}

ok1 :: (test: int, nums: []int) -> bool {
    n := nums.count;
    x := nums[n-1];
    if n == 1 {
        return test == x;
    }
    sub := nums;
    sub.count -= 1;
    a := test > x && ok1(test-x, sub);
    b := test%x == 0 && ok1(test/x, sub);
    return a || b;
}

part1 :: () {
    sum := 0;
    for eq : equations {
        if ok1(eq.test, eq.nums) {
            sum += eq.test;
        }
    }
    print("%\n", sum);
}

prefix :: (x: int, y: int) -> int {
    pow := 10;
    n := x;
    while n >= 10 {
        pow *= 10;
        n /= 10;
    }
    if y%pow != x {
        return 0;
    }
    return y / pow;
}


ok2 :: (test: int, nums: []int) -> bool {
    n := nums.count;
    x := nums[n-1];
    if n == 1 {
        return test == x;
    }
    sub := nums;
    sub.count -= 1;
    a := test > x && ok2(test-x, sub);
    b := test%x == 0 && ok2(test/x, sub);
    c := prefix(x, test) > 0 && ok2(prefix(x, test), sub);
    return a || b || c;
}

part2 :: () {
    sum := 0;
    for eq : equations {
        if ok2(eq.test, eq.nums) {
            sum += eq.test;
        }
    }
    print("%\n", sum);
}

main :: () {
    parse();
    part1(); // 3312271365652
    part2(); // 509463489296712
}

#run {
    set_build_options_dc(.{ do_output = false, write_added_strings = false });
    main();
}

#import "Basic";
#import "Compiler";
#import "File";
#import "String";
