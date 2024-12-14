#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define MAX_ROBOTS 1000

#define WIDTH  101
#define HEIGHT 103

typedef struct {
    int x, y, vx, vy;
} Robot;

Robot g_robots[MAX_ROBOTS];
int   count;

void parse(void) {
    FILE* f = fopen("2024/14/input", "r");
    if (!f) {
        perror("input");
        exit(1);
    }
    Robot r;
    while (fscanf(f, " p=%d,%d v=%d,%d", &r.x, &r.y, &r.vx, &r.vy) == 4) {
        g_robots[count++] = r;
    }
    fclose(f);
}

void move(Robot* robots) {
    for (int i = 0; i < count; i++) {
        Robot* r = &robots[i];
        r->x     = (r->x + r->vx + WIDTH) % WIDTH;
        r->y     = (r->y + r->vy + HEIGHT) % HEIGHT;
    }
}

void part1(void) {
    Robot robots[MAX_ROBOTS];
    memcpy(robots, g_robots, (size_t)count * sizeof(Robot));

    for (int i = 0; i < 100; i++) {
        move(robots);
    }

    int a = 0, b = 0, c = 0, d = 0;

    int mx = WIDTH / 2;
    int my = HEIGHT / 2;

    for (int i = 0; i < count; i++) {
        Robot r = robots[i];
        if (r.x < mx && r.y < my) {
            a++;
        } else if (r.x < mx && my < r.y) {
            b++;
        } else if (mx < r.x && r.y < my) {
            c++;
        } else if (mx < r.x && my < r.y) {
            d++;
        }
    }

    printf("%d\n", a * b * c * d);
}

bool find_below(Robot* robots, Robot r, int dy) {
    for (int j = 0; j < count; j++) {
        if (robots[j].x == r.x && robots[j].y == r.y + dy) {
            return true;
        }
    }
    return false;
}

#define LINE_LEN 7

bool is_line(Robot* robots, Robot r) {
    for (int dy = 1; dy < LINE_LEN; dy++) {
        if (!find_below(robots, r, dy)) {
            return false;
        }
    }
    return true;
}

bool is_tree(Robot* robots) {
    for (int i = 0; i < count; i++) {
        if (is_line(robots, robots[i])) {
            return true;
        }
    }
    return false;
}

void part2(void) {
    Robot robots[MAX_ROBOTS];
    memcpy(robots, g_robots, (size_t)count * sizeof(Robot));

    int t = 0;
    while (!is_tree(robots)) {
        t++;
        move(robots);
    }
    printf("%d\n", t);
}

int main(void) {
    parse();
    part1(); // 224554908
    part2(); // 6644
}
