grid       : [][]u8;
size       : int;
directions : []u8;

parse :: () {
    _, a, b := split_from_left(trim(read_entire_file("input")), "\n\n");

    lines := split(a, "\n");
    size = lines.count;
    grid = NewArray(size, []u8);
    for line, i : lines {
        grid[i] = cast([]u8) line;
    }

    directions = cast([]u8) replace(b, "\n", "");
}

Pos :: struct {
    x: int;
    y: int;
}

up    :: (p: Pos) -> Pos { return .{p.x, p.y - 1}; }
down  :: (p: Pos) -> Pos { return .{p.x, p.y + 1}; }
left  :: (p: Pos) -> Pos { return .{p.x - 1, p.y}; }
right :: (p: Pos) -> Pos { return .{p.x + 1, p.y}; }

at  :: (p: Pos) -> u8  { return grid[p.y][p.x]; }
set :: (p: Pos, b: u8) { grid[p.y][p.x] = b; }

Dir :: #type (Pos) -> Pos;

char_to_dir :: (c: u8) -> Dir {
    if c == {
        case #char "^"; return up;
        case #char ">"; return right;
        case #char "v"; return down;
        case #char "<"; return left;
    }
    return null;
}

push :: (p: Pos, dir: Dir) -> bool {
    q := p;
    while at(q) == #char "O" {
        q = dir(q);
    }
    if at(q) != #char "." {
        return false;
    }
    set(q, #char "O");
    set(p, #char ".");
    return true;
}

part1 :: () {
    curr: Pos;

    for y : 0..size-1 {
        for x : 0..size-1 {
            p := Pos.{x, y};
            if at(p) == #char "@" {
                set(p, #char ".");
                curr = p;
                break y;
            }
        }
    }

    for char : directions {
        dir := char_to_dir(char);
        next := dir(curr);
        if at(next) == #char "." || at(next) == #char "O" && push(next, dir) {
            curr = next;
        }
    }

    sum := 0;
    for y : 0..size-1 {
        for x : 0..size-1 {
            if at(Pos.{x, y}) == #char "O" {
                sum += 100*y + x;
            }
        }
    }
    print("%\n", sum);
}

#run {
    set_build_options_dc(.{ do_output = false });
    parse();
    part1(); // 1487337
}

#import "Basic";
#import "Compiler";
#import "File";
#import "String";
