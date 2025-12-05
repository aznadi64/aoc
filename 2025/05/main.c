#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>

#define MAX_RANGES 1000
#define MAX_IDS    2000

typedef struct {
    long from, to;
} Range;

Range ranges[MAX_RANGES];
int   range_count;

long ids[MAX_IDS];
int  id_count;

void parse(void) {
    FILE* f = fopen("2025/05/input", "r");
    if (!f) {
        perror("input");
        exit(1);
    }
    char line[64];
    while (fgets(line, sizeof line, f) && line[0] != '\n') {
        Range* r = &ranges[range_count++];
        sscanf(line, "%ld-%ld", &r->from, &r->to);
    }
    while (fscanf(f, "%ld", &ids[id_count]) == 1) {
        id_count++;
    }
    fclose(f);
}

bool is_fresh(long id) {
    for (int i = 0; i < range_count; i++) {
        if (ranges[i].from <= id && id <= ranges[i].to) {
            return true;
        }
    }
    return false;
}

void part1(void) {
    int ans = 0;
    for (int i = 0; i < id_count; i++) {
        if (is_fresh(ids[i])) {
            ans++;
        }
    }
    printf("%d\n", ans);
}

int cmp(const void* a, const void* b) {
    long x = ((const Range*)a)->from;
    long y = ((const Range*)b)->from;
    return (x > y) - (x < y);
}

void part2(void) {
    qsort(ranges, (size_t)range_count, sizeof(Range), cmp);

    int n = 1;
    for (int i = 1; i < range_count; i++) {
        Range r = ranges[i];
        if (ranges[n - 1].to < r.from) {
            ranges[n++] = r;
        } else if (r.to > ranges[n - 1].to) {
            ranges[n - 1].to = r.to;
        }
    }

    long ans = 0;
    for (int i = 0; i < n; i++) {
        ans += ranges[i].to - ranges[i].from + 1;
    }
    printf("%ld\n", ans);
}

int main(void) {
    parse();
    part1(); // 798
    part2(); // 366181852921027
}
