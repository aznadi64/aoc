const fs = require('fs');

const grid = fs.readFileSync('2025/07/input', 'utf8').trimEnd().split('\n');
const width = grid[0].length;

const startY = grid.findIndex((row) => row.includes('S'));
const startX = grid[startY].indexOf('S');

function part1() {
  const beams = new Array(width);
  beams[startX] = true;
  let splits = 0;
  for (const row of grid.slice(startY + 1)) {
    for (let x = 0; x < width; x++) {
      if (row[x] === '^' && beams[x]) {
        splits++;
        beams[x - 1] = true;
        beams[x] = false;
        beams[x + 1] = true;
      }
    }
  }
  console.log(splits);
}

function part2() {
  const timelines = new Array(width).fill(0);
  timelines[startX] = 1;
  for (const row of grid.slice(startY + 1)) {
    for (let x = 0; x < width; x++) {
      if (row[x] === '^') {
        timelines[x - 1] += timelines[x];
        timelines[x + 1] += timelines[x];
        timelines[x] = 0;
      }
    }
  }
  let total = 0;
  for (const n of timelines) {
    total += n;
  }
  console.log(total);
}

part1(); // 1570
part2(); // 15118009521693
