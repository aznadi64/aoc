open String
open List
open Printf

type rotation = {
  dir:   int;
  steps: int;
}

let parse_rotation line =
  Scanf.sscanf line "%c%d" (fun dir steps -> {dir = if dir = 'R' then 1 else -1 ; steps})

let rotations =
  In_channel.with_open_bin "2025/01/input" In_channel.input_all
  |> trim
  |> split_on_char '\n'
  |> map parse_rotation

let part1 () =
  let ptr = ref 50 in
  let ans = ref 0 in

  let rotate rot =
    ptr := !ptr + rot.dir * rot.steps;
    if !ptr mod 100 = 0 then ans := !ans + 1
  in

  iter rotate rotations;
  printf "%d\n" !ans

let part2 () =
  let ptr = ref 50 in
  let ans = ref 0 in

  let rotate rot =
    for _ = 1 to rot.steps do
      ptr := !ptr + rot.dir;
      if !ptr mod 100 = 0 then ans := !ans + 1
    done
  in

  iter rotate rotations;
  printf "%d\n" !ans

let () =
  part1 (); (* 1135 *)
  part2 (); (* 6558 *)
