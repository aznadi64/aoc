open Base
open Stdio

let lines2 input =
  let rec loop acc1 acc2 in_first = function
    | [] -> (List.rev acc1, List.rev acc2)
    | line :: rest ->
        if in_first then
          if String.is_empty line then
            loop acc1 acc2 false rest
          else
            loop (line :: acc1) acc2 true rest
        else
          loop acc1 (line :: acc2) false rest in
  loop [] [] true (In_channel.read_lines input)

let rule_lines, update_lines = lines2 "2024/05/input"

let rule_key a b =
  a * 100 + b

let rules = rule_lines
  |> List.map ~f:(fun line ->
      match String.split line ~on:'|' with
        | [ a; b ] -> rule_key (Int.of_string a) (Int.of_string b)
        | _ -> failwith "invalid rule")
  |> Set.of_list (module Int)

let updates = update_lines
  |> List.map ~f:(fun line ->
      String.split line ~on:','
      |> Array.of_list
      |> Array.map ~f:Int.of_string)
  |> Array.of_list

let cmp a b =
  if Set.mem rules (rule_key a b) then -1 else 1

let is_ordered u =
  let ans = ref true in
  for i = 1 to Array.length u - 1 do
    if cmp u.(i-1) u.(i) > 0 then
      ans := false
  done;
  !ans

let part1 () =
  let sum = ref 0 in
  Array.iter updates ~f:(fun u ->
      if is_ordered u then
        sum := !sum + u.(Array.length u / 2)
    );
  printf "%d\n" !sum

let part2 () =
  let sum = ref 0 in
  Array.iter updates ~f:(fun u ->
      if not (is_ordered u) then
        (Array.sort u ~compare:cmp;
         sum := !sum + u.(Array.length u / 2))
    );
  printf "%d\n" !sum

let () =
  part1 (); (* 4609 *)
  part2 (); (* 5723 *)
