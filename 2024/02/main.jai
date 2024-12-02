reports : [..][..]int;

parse :: () {
    data, ok := read_entire_file("input");
    assert(ok, "failed to read input");
    lines := split(trim(data), "\n");
    for lines {
        report : [..]int;
        for split(it, " ") {
            array_add(*report, to_integer(it));
        }
        array_add(*reports, report);
    }
}

is_safe :: (report : [..]int) -> bool {
    d0 := report[1] - report[0];
    for i : 1..report.count-1 {
        d := report[i] - report[i-1];
        if d == 0 || abs(d) > 3 || d*d0 < 0 {
            return false;
        }
    }
    return true;
}

part1 :: () {
    sum := 0;
    for reports {
        if is_safe(it) {
            sum += 1;
        }
    }
    print("%\n", sum);
}

is_safe_with_dampener :: (report : [..]int) -> bool {
    if is_safe(report) {
        return true;
    }
    for i : 0..report.count-1 {
        report_: [..]int;
        array_copy(*report_, report);
        array_ordered_remove_by_index(*report_, i);
        if is_safe(report_) {
            return true;
        }
    }
    return false;
}

part2 :: () {
    sum := 0;
    for reports {
        if is_safe_with_dampener(it) {
            sum += 1;
        }
    }
    print("%\n", sum);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    part1(); // 591
    part2(); // 621
}

#import "Basic";
#import "Compiler";
#import "File";
#import "Math";
#import "String";
