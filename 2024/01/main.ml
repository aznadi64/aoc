open Base
open Stdio

let left, right = In_channel.read_lines "2024/01/input"
  |> Array.of_list
  |> Array.map ~f:(fun line ->
      line
      |> String.split ~on:' '
      |> function | [ l; _; _; r ] -> Int.of_string l, Int.of_string r
                  | _ -> failwith "invalid list")
  |> Array.unzip

let part1 () =
  Array.sort ~compare left;
  Array.sort ~compare right;
  let sum = ref 0 in
  for i = 0 to Array.length left - 1 do
    sum := !sum + abs (left.(i) - right.(i))
  done;
  printf "%d\n" !sum

let part2 () =
  let sum = ref 0 in
  Array.iter left ~f:(fun x ->
      Array.iter right ~f:(fun y -> sum := !sum + (if x = y then x else 0))
    );
  printf "%d\n" !sum

let () =
  part1 (); (* 2164381 *)
  part2 (); (* 20719933 *)
