let nth n l = List.nth l n

let lines =
  In_channel.with_open_bin "2024/17/input" In_channel.input_all
  |> String.trim
  |> String.split_on_char '\n'
;;

let a =
  lines
  |> nth 0
  |> String.split_on_char ' '
  |> nth 2
  |> int_of_string

let prog =
  lines
  |> nth 4
  |> String.split_on_char ' '
  |> nth 1
  |> String.split_on_char ','
  |> List.map int_of_string
  |> Array.of_list
;;

let run a =
  let a = ref a in
  let b = ref 0 in
  let c = ref 0 in
  let out = ref [] in
  let ptr = ref 0 in
  while !ptr < Array.length prog do
    let opcode = prog.(!ptr) in
    let operand = prog.(!ptr + 1) in
    let value =
      match operand with
        | 4 -> !a
        | 5 -> !b
        | 6 -> !c
        | _ -> operand
    in
    (match opcode with
      | 0 -> a := !a lsr value
      | 1 -> b := !b lxor operand
      | 2 -> b := value mod 8
      | 3 -> if !a <> 0 then ptr := operand - 2
      | 4 -> b := !b lxor !c
      | 5 -> out := (value mod 8) :: !out
      | 6 -> b := !a lsr value
      | 7 -> c := !a lsr value
      | _ -> ());
    ptr := !ptr + 2
  done;
  List.rev !out
;;

let part1 () =
  run a
  |> List.map string_of_int
  |> String.concat ","
  |> print_endline

let part2 () =
  let a = ref 0 in
  let n = Array.length prog in
  for i = n - 1 downto 0 do
    a := !a lsl 3;
    let want = Array.sub prog i (n - i) |> Array.to_list in
    while run !a <> want do
      a := !a + 1
    done
  done;
  Printf.printf "%d\n" !a
;;

let () =
  part1 (); (* 2,0,4,2,7,0,1,0,3 *)
  part2 (); (* 265601188299675 *)
