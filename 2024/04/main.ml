open Base
open Stdio

let grid = In_channel.read_lines "2024/04/input"
  |> List.map ~f:String.to_array
  |> Array.of_list

let size = Array.length grid

let is_valid x y = 0 <= x && x < size && 0 <= y && y < size

let (<>) = Char.(<>)

let count1 x y =
  if grid.(y).(x) <> 'X' then
    0
  else
    let count = ref 0 in
    for dx = -1 to 1 do
      for dy = -1 to 1 do
        if is_valid (x+3*dx) (y+3*dy) then
          let word = grid.(y).(x),
                     grid.(y+dy).(x+dx),
                     grid.(y+2*dy).(x+2*dx),
                     grid.(y+3*dy).(x+3*dx) in
          match word with
            | 'X', 'M', 'A', 'S' -> count := !count + 1
            | _ -> ()
      done
    done;
    !count

let part1 () =
  let sum = ref 0 in
  for x = 0 to size-1 do
    for y = 0 to size-1 do
      sum := !sum + count1 x y
    done
  done;
  printf "%d\n" !sum

let count2 x y =
  if grid.(y).(x) <> 'A' then
    0
  else
    let word = grid.(y-1).(x-1),
               grid.(y-1).(x+1),
               grid.(y+1).(x+1),
               grid.(y+1).(x-1) in
    match word with
      | 'M', 'M', 'S', 'S'
      | 'M', 'S', 'S', 'M'
      | 'S', 'M', 'M', 'S'
      | 'S', 'S', 'M', 'M' -> 1
      | _ -> 0

let part2 () =
  let sum = ref 0 in
  for x = 1 to size-2 do
    for y = 1 to size-2 do
      sum := !sum + count2 x y
    done
  done;
  printf "%d\n" !sum

let () =
  part1 (); (* 2397 *)
  part2 (); (* 1824 *)
