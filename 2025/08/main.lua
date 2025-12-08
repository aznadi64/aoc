local positions = {}
local pairs = {}

local function parse()
  for line in io.lines('2025/08/input') do
    local x, y, z = line:match('(%d+),(%d+),(%d+)')
    table.insert(positions, {
      x = tonumber(x),
      y = tonumber(y),
      z = tonumber(z),
    })
  end

  for i = 1, #positions do
    for j = i + 1, #positions do
      local a = positions[i]
      local b = positions[j]
      table.insert(pairs, {
        a = a,
        b = b,
        dist2 = (a.x - b.x) ^ 2 + (a.y - b.y) ^ 2 + (a.z - b.z) ^ 2,
      })
    end
  end

  table.sort(pairs, function(p, q)
    return p.dist2 < q.dist2
  end)
end

local function index(circuits, p)
  for i, circuit in ipairs(circuits) do
    for _, x in ipairs(circuit) do
      if x == p then
        return i
      end
    end
  end
end

local function join(circuits, a, b)
  local i = index(circuits, a)
  local j = index(circuits, b)
  if i ~= j then
    table.move(circuits[j], 1, #circuits[j], #circuits[i] + 1, circuits[i])
    table.remove(circuits, j)
  end
end

local function singletons()
  local circuits = {}
  for i, p in ipairs(positions) do
    circuits[i] = { p }
  end
  return circuits
end

local function part1()
  local circuits = singletons()

  for i = 1, 1000 do
    join(circuits, pairs[i].a, pairs[i].b)
  end

  table.sort(circuits, function(c, d)
    return #c > #d
  end)

  local ans = #circuits[1] * #circuits[2] * #circuits[3]
  print(ans)
end

local function part2()
  local circuits = singletons()

  for _, pair in ipairs(pairs) do
    join(circuits, pair.a, pair.b)
    if #circuits == 1 then
      print(pair.a.x * pair.b.x)
      return
    end
  end
end

parse()
part1() -- 75680
part2() -- 8995844880
