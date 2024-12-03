mem : string;

parse :: () {
    data, ok := read_entire_file("input");
    assert(ok, "failed to read input");
    mem = data;
}


substr :: (s: string, i: int, count: int) -> string {
    sub := s;
    sub.data += i;
    sub.count = count;
    return sub;
}

is_match :: (s: string, i: int, pattern: string) -> bool {
    if i + pattern.count > s.count {
        return false;
    }
    return pattern == substr(s, i, pattern.count);
}

parse_number :: (s: string, i: int, value: *int) -> int {
    start := i;
    while i < s.count && is_digit(s[i]) && i - start < 3 {
        value.* = value.* * 10 + cast(int) (s[i] - #char "0");
        i += 1;
    }
    return i - start;
}

mul :: (s: string, i: int) -> int {
    if !is_match(s, i, "mul(") {
        return 0;
    }
    i += 4;

    x: int;
    i += parse_number(s, i, *x);


    if i >= s.count || s[i] != #char "," {
        return 0;
    }
    i += 1;

    y: int;
    i += parse_number(s, i, *y);

    if i >= s.count || s[i] != #char ")" {
        return 0;
    }

    return x * y;
}

prod :: (s: string) -> int {
    sum := 0;
    for i : 0..s.count-1 {
        sum += mul(s, i);
    }
    return sum;
}

part1 :: () {
    print("%\n", prod(mem));
}

part2 :: () {
    sum := 0;
    enabled := true;

    for i : 0..mem.count-1 {
        if is_match(mem, i, "do()") {
            enabled = true;
        } else if is_match(mem, i, "don't()") {
            enabled = false;
        } else if enabled {
            sum += mul(mem, i);
        }
    }

    print("%\n", sum);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    part1(); // 173517243
    part2(); // 100450138
}

#import "Basic";
#import "Compiler";
#import "File";
