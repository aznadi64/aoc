rules   : Table(int, bool);
updates : [..][..]int;

rule_key :: (a: int, b: int) -> int { return a * 1000 + b; }

parse :: () {
    data, ok := read_entire_file("input");
    sections := split(trim(data), "\n\n");
    for split(sections[0], "\n") {
        pages := split(it, "|");
        a := to_integer(pages[0]);
        b := to_integer(pages[1]);
        table_add(*rules, rule_key(a, b), true);
    }
    for split(sections[1], "\n") {
        update: [..]int;
        for split(it, ",") {
            array_add(*update, to_integer(it));
        }
        array_add(*updates, update);
    }
}

cmp :: (a: int, b: int) -> int {
    if table_contains(*rules, rule_key(a, b)) {
        return -1;
    }
    return 1;
}

is_ordered :: (u: [..]int) -> bool {
    for i : 1..u.count-1 {
        if cmp(u[i-1], u[i]) > 0 {
            return false;
        }
    }
    return true;
}

part1 :: () {
    sum := 0;
    for u : updates {
        if is_ordered(u) {
            sum += u[u.count/2];
        }
    }
    print("%\n", sum);
}

part2 :: () {
    sum := 0;
    for u : updates {
        if !is_ordered(u) {
            quick_sort(u, cmp);
            sum += u[u.count/2];
        }
    }
    print("%\n", sum);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    part1(); // 4609
    part2(); // 5723
}

#import "Basic";
#import "Compiler";
#import "File";
#import "Hash_Table";
#import "Sort";
#import "String";
