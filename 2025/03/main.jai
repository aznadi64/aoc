banks: []string;

parse :: () {
    banks = split(trim(read_entire_file("input")), "\n");
}

solve_with :: (n: int) {
    ans := 0;
    for bank : banks {
        joltage := 0;
        start := 0;
        for i : 0..n-1 {
            remaining := n - 1 - i;
            best := start;
            for j : start..bank.count-remaining-1 {
                if bank[j] > bank[best] {
                    best = j;
                }
            }
            joltage = joltage*10 + bank[best] - #char "0";
            start = best + 1;
        }
        ans += joltage;
    }
    print("%\n", ans);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    solve_with(2);  // 17443
    solve_with(12); // 172167155440541
}

#import "Basic";
#import "Compiler";
#import "File";
#import "String";
