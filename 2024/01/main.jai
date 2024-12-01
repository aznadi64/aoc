n     : int;
left  : [..]int;
right : [..]int;

parse :: () {
    data, ok := read_entire_file("input"); // Path relative to the Jai file.
    assert(ok, "failed to read input");
    lines := split(trim(data), "\n");
    n = lines.count;
    for lines {
        f := split(it, "   ");
        array_add(*left, to_integer(f[0]));
        array_add(*right, to_integer(f[1]));
    }
}

part1 :: () {
    cmp :: (a: int, b: int) -> int { return a - b; }
    quick_sort(left, cmp);
    quick_sort(right, cmp);
    sum := 0;
    for i : 0..n-1 {
        sum += abs(left[i] - right[i]);
    }
    print("%\n", sum);
}

part2 :: () {
    sum := 0;
    for i : 0..n-1 {
        for j : 0..n-1 {
            if left[i] == right[j] {
                sum += left[i];
            }
        }
    }
    print("%\n", sum);
}

main :: () {
    parse();
    part1(); // 2164381
    part2(); // 20719933
}

#run {
    set_build_options_dc(.{ do_output = false });
    main();
}

#import "Basic";
#import "Compiler";
#import "File";
#import "Math";
#import "Sort";
#import "String";
