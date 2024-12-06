grid  : [][]u8;
size  : int;
start : Pos;

Pos :: struct {
    x: int;
    y: int;
}

operator !  :: (p: Pos) -> bool { return !(0 <= p.x && p.x < size && 0 <= p.y && p.y < size); }
operator == :: (a: Pos, b: Pos) -> bool { return a.x == b.x && a.y == b.y; }

Dir :: enum {
    up;
    right;
    down;
    left;
}

move :: (p: Pos, dir: Dir) -> Pos {
    r := p;
    r.x += int.[0, 1, 0, -1][dir];
    r.y += int.[-1, 0, 1, 0][dir];
    return r;
}

turn :: (dir: Dir) -> Dir { return ((dir + 1) % 4); }

hash :: (p: Pos) -> u32 { return cast(u32)(p.y * 1000 + p.x); }
cmp  :: (a: Pos, b: Pos) -> bool { return a == b; }

Pos_Set :: Table(Pos, struct{}, hash, cmp);

pos_set_add :: (s: *Pos_Set, p: Pos) { table_set(s, p, .{}); }

parse :: () {
    lines := split(trim(read_entire_file("input")), "\n");
    size = lines.count;
    grid.data = alloc(size * size_of([]u8));
    grid.count = size;
    for y : 0..size-1 {
        row: []u8;
        row.data = alloc(size);
        row.count = size;
        for x : 0..size-1 {
            row[x] = lines[y][x];
            if lines[y][x] == #char "^" {
                start = Pos.{x, y};
            }
        }
        grid[y] = row;
    }
}

visited_positions :: () -> Pos_Set {
    pos := start;
    dir := Dir.up;
    visited: Pos_Set;
    pos_set_add(*visited, pos);
    while true {
        next := move(pos, dir);
        if !next {
            break;
        }
        if grid[next.y][next.x] == #char "#" {
            dir = turn(dir);
            continue;
        }
        pos_set_add(*visited, next);
        pos = next;
    }
    return visited;
}

part1 :: () {
    print("%\n", visited_positions().count);
}

loops :: (block: Pos) -> bool {
    if block == start {
        return false;
    }
    pos := start;
    dir := Dir.up;

    // This repeated allocation could be the reason why Jai's part 2 is slow,
    // but allocating outside once and reusing requires us to zero everything
    // before each call to loops, resulting in the same performance.
    visited: [..]int;
    array_resize(*visited, size * size);

    while true {
        pos_key := pos.y * size + pos.x;
        dir_bit := 1 << dir;
        if (visited[pos_key] & dir_bit) != 0 {
            return true;
        }
        visited[pos_key] |= dir_bit;
        next := move(pos, dir);
        if !next {
            return false;
        }
        if next == block || grid[next.y][next.x] == #char "#" {
            dir = turn(dir);
            continue;
        }
        pos = next;
    }
    return false;
}

// BUG: Part 2 is considerably slower than the Go version. No idea why!
part2 :: () {
    sum := 0;
    for visited_positions() {
        if loops(it_index) {
            sum += 1;
        }
    }
    print("%\n", sum);
}

main :: () {
    parse();
    part1(); // 4890
    part2(); // 1995
}

#run {
    set_build_options_dc(.{ do_output = false, write_added_strings = false });
    main();
}

#import "Basic";
#import "Compiler";
#import "File";
#import "Hash_Table";
#import "String";
