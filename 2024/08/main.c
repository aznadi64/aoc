#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>

#define MAX_SIZE 100

char grid[MAX_SIZE][MAX_SIZE];
int  size;

bool is_valid(int x, int y) {
    return 0 <= x && x < size && 0 <= y && y < size;
}

void parse(void) {
    FILE* f = fopen("2024/08/input", "r");
    if (!f) {
        perror("failed to read input");
        exit(1);
    }
    while (fgets(grid[size], MAX_SIZE, f)) {
        size++;
    }
    fclose(f);
}

void print_count(bool antinodes[MAX_SIZE][MAX_SIZE]) {
    int count = 0;
    for (int y = 0; y < size; y++) {
        for (int x = 0; x < size; x++) {
            if (antinodes[y][x]) {
                count++;
            }
        }
    }
    printf("%d\n", count);
}

void part1(void) {
    bool antinodes[MAX_SIZE][MAX_SIZE] = {0};
    for (int y1 = 0; y1 < size; y1++) {
        for (int x1 = 0; x1 < size; x1++) {
            if (grid[y1][x1] == '.') {
                continue;
            }
            for (int y2 = y1; y2 < size; y2++) {
                int start = y2 == y1 ? x1 + 1 : 0;
                for (int x2 = start; x2 < size; x2++) {
                    if (grid[y1][x1] == grid[y2][x2]) {
                        int x = 2 * x1 - x2;
                        int y = 2 * y1 - y2;
                        if (is_valid(x, y)) {
                            antinodes[y][x] = true;
                        }
                        x = 2 * x2 - x1;
                        y = 2 * y2 - y1;
                        if (is_valid(x, y)) {
                            antinodes[y][x] = true;
                        }
                    }
                }
            }
        }
    }
    print_count(antinodes);
}

void part2(void) {
    bool antinodes[MAX_SIZE][MAX_SIZE] = {0};
    for (int y1 = 0; y1 < size; y1++) {
        for (int x1 = 0; x1 < size; x1++) {
            if (grid[y1][x1] == '.') {
                continue;
            }
            for (int y2 = y1; y2 < size; y2++) {
                int start = y2 == y1 ? x1 + 1 : 0;
                for (int x2 = start; x2 < size; x2++) {
                    if (grid[y1][x1] == grid[y2][x2]) {
                        int x = x1;
                        int y = y1;
                        while (is_valid(x, y)) {
                            antinodes[y][x] = true;
                            x += x1 - x2;
                            y += y1 - y2;
                        }
                        x = x2;
                        y = y2;
                        while (is_valid(x, y)) {
                            antinodes[y][x] = true;
                            x -= x1 - x2;
                            y -= y1 - y2;
                        }
                    }
                }
            }
        }
    }
    print_count(antinodes);
}

int main(void) {
    parse();
    part1(); // 259
    part2(); // 927
}
