import "input" as input : Str

ids = input.trim().split_on("\n").keep_oks(I64.from_str)

compact = |l| match l {
	[a, b, .. as rest] if a == b => compact(rest.prepend(b))
	[a, .. as rest] => compact(rest).prepend(a)
	[] => []
}

compacted_ids = compact(ids.sort_by_reversed(|x| ids.count_if(|y| y == x)))

prod = |l| match l {
	[x, y, z, ..] => x * y * z
	_ => crash "bad input"
}

println! = |x| echo!("${Str.inspect(x)}\n")

part1! = || println!(prod(compacted_ids))

part2! = || println!(prod(compacted_ids.rev()))

main! = |_| {
	part1!() # 609261609
	part2!() # 136550880
	Ok({})
}
