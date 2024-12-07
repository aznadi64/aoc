open Base
open Stdio

type equation = {
  test: int;
  nums: int list;
}

let equations = In_channel.read_lines "2024/07/input"
  |> List.map ~f:(fun line ->
      match String.split line ~on:':' with
        | [l; r] -> {
            test = Int.of_string l;
            nums = String.strip r
              |> String.split ~on:' '
              |> List.map ~f:Int.of_string;
          }
        | _ -> failwith "invalid equation")

let rec ok1 test nums =
  match List.rev nums with
    | [] -> false
    | [x] -> test = x
    | x :: rest ->
        let rest = List.rev rest in
        let a = test > x && ok1 (test-x) rest in
        let b = test%x = 0 && ok1 (test/x) rest in
        a || b

let part1 () =
  let sum = ref 0 in
  List.iter equations ~f:(fun eq -> if ok1 eq.test eq.nums then sum := !sum + eq.test);
  printf "%d\n" !sum

let prefix x y =
  let pow = ref 10 in
  let n = ref x in
  while !n >= 10 do
    pow := !pow * 10;
    n := !n / 10
  done;
  if y % !pow <> x then 0 else y / !pow

let rec ok2 test nums =
  match List.rev nums with
    | [] -> false
    | [x] -> test = x
    | x :: rest ->
        let rest = List.rev rest in
        let a = test > x && ok2 (test-x) rest in
        let b = test%x = 0 && ok2 (test/x) rest in
        let c = prefix x test > 0 && ok2 (prefix x test) rest in
        a || b || c

let part2 () =
  let sum = ref 0 in
  List.iter equations ~f:(fun eq -> if ok2 eq.test eq.nums then sum := !sum + eq.test);
  printf "%d\n" !sum

let () =
  part1 (); (* 3312271365652 *)
  part2 (); (* 509463489296712 *)
