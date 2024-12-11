grid       : []string;
size       : int;
trailheads : [..]Pos;

Pos :: struct {
    x: int;
    y: int;
}

valid  :: (p: Pos) -> bool { return 0 <= p.x && p.x < size && 0 <= p.y && p.y < size; }
height :: (p: Pos) -> u8   { return grid[p.y][p.x] - #char "0"; }

parse :: () {
    data, ok := read_entire_file("input");
    assert(ok, "failed to read input");
    grid = split(trim(data), "\n");
    size = grid.count;
    for x : 0..size-1 {
        for y : 0..size-1 {
            if grid[y][x] == #char "0" {
                array_add(*trailheads, Pos.{x, y});
            }
        }
    }
}

climbable_neighbors :: (p: Pos) -> [..]Pos {
    out: [..]Pos;
    neighbors := Pos.[.{p.x, p.y+1}, .{p.x, p.y-1}, .{p.x+1, p.y}, .{p.x-1, p.y}];
    for n : neighbors {
        if valid(n) && height(n) == height(p) + 1 {
            array_add(*out, n);
        }
    }
    return out;
}

part1 :: () {
    score := 0;
    seen: [..]bool;
    array_resize(*seen, size * size);
    for head : trailheads {
        memset(seen.data, 0, seen.count);
        queue: [..]Pos;
        array_add(*queue, head);
        i := 0;
        while i < queue.count {
            curr := queue[i];
            i += 1;
            for next : climbable_neighbors(curr) {
                if height(next) == 9 {
                    key := next.y * size + next.x;
                    if !seen[key] {
                        seen[key] = true;
                        score += 1;
                    }
                } else {
                    array_add(*queue, next);
                }
            }
        }
    }
    print("%\n", score);
}

part2 :: () {
    rating := 0;
    for head : trailheads {
        queue: [..]Pos;
        array_add(*queue, head);
        i := 0;
        while i < queue.count {
            curr := queue[i];
            i += 1;
            for next : climbable_neighbors(curr) {
                if height(next) == 9 {
                    rating += 1;
                } else {
                    array_add(*queue, next);
                }
            }
        }
    }
    print("%\n", rating);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    part1(); // 517
    part2(); // 1116
}

#import "Basic";
#import "Compiler";
#import "File";
#import "String";
