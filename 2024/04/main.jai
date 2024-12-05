grid : [][]u8;
size : int;

parse :: () {
    data, ok := read_entire_file("input");
    assert(ok, "failed to read input");

    lines := split(trim(data), "\n");
    size = lines.count;

    grid.data = alloc(size * size_of([]u8));
    grid.count = size;

    for y : 0..size-1 {
        row: []u8;
        row.data = alloc(size);
        row.count = size;
        for x : 0..size-1 {
            row[x] = lines[y][x];
        }
        grid[y] = row;
    }
}

is_valid :: (x: int, y: int) -> bool {
    return 0 <= x && x < size && 0 <= y && y < size;
}

count1 :: (x: int, y: int) -> int {
    if grid[y][x] != #char "X" {
        return 0;
    }
    count := 0;
    for dx : -1..1 {
        for dy : -1..1 {
            if !is_valid(x+3*dx, y+3*dy) {
                continue;
            }
            word := u8.[
                grid[y][x],
                grid[y+dy][x+dx],
                grid[y+2*dy][x+2*dx],
                grid[y+3*dy][x+3*dx],
            ];
            if cast(string) word == "XMAS" {
                count += 1;
            }
        }
    }
    return count;
}

part1 :: () {
    sum := 0;
    for x : 0..size-1 {
        for y : 0..size-1 {
            sum += count1(x, y);
        }
    }
    print("%\n", sum);
}

count2 :: (x: int, y: int) -> int {
    if grid[y][x] != #char "A" {
        return 0;
    }
    word := u8.[
        grid[y-1][x-1],
        grid[y-1][x+1],
        grid[y+1][x+1],
        grid[y+1][x-1],
    ];
    if array_find(string.["MMSS", "MSSM", "SMMS", "SSMM"], cast(string) word) {
        return 1;
    }
    return 0;
}

part2 :: () {
    sum := 0;
    for x : 1..size-2 {
        for y : 1..size-2 {
            sum += count2(x, y);
        }
    }
    print("%\n", sum);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    part1(); // 2397
    part2(); // 1824
}

#import "Basic";
#import "Compiler";
#import "File";
#import "String";
