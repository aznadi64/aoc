#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define MAX_DISK_SIZE 200000

long disk[MAX_DISK_SIZE];
long disk_size;

void parse(void) {
    FILE* f = fopen("2024/09/input", "r");
    if (!f) {
        perror("input");
        exit(1);
    }
    long i = 0;
    long c;
    while ((c = fgetc(f)) != EOF && c != '\n') {
        long id = i % 2 == 0 ? i / 2 : -1;
        long n  = c - '0';
        if (disk_size + n > MAX_DISK_SIZE) {
            fprintf(stderr, "disk too large\n");
            exit(1);
        }
        for (long j = 0; j < n; j++) {
            disk[disk_size++] = id;
        }
        i++;
    }
    fclose(f);
}

long checksum(const long* d) {
    long sum = 0;
    for (long i = 0; i < disk_size; i++) {
        if (d[i] != -1) {
            sum += i * d[i];
        }
    }
    return sum;
}

void part1(void) {
    static long d[MAX_DISK_SIZE];
    memcpy(d, disk, (size_t)disk_size * sizeof(long));
    for (long l = 0, r = disk_size - 1; l < r;) {
        if (d[r] != -1 && d[l] == -1) {
            d[l] = d[r];
            d[r] = -1;
        }
        if (d[l] != -1) {
            l++;
        }
        if (d[r] == -1) {
            r--;
        }
    }
    printf("%ld\n", checksum(d));
}

void next_file(const long* d, long* head, long* start, long* end) {
    long e = *head;
    while (e >= 0 && d[e] == -1) {
        e--;
    }
    if (e < 0) {
        *start = -1;
        *end   = -1;
        return;
    }
    long s = e;
    while (s >= 0 && d[s] == d[e]) {
        s--;
    }
    *head  = s;
    *start = s + 1;
    *end   = e;
}

long next_blank_start(const long* d, long head, long size) {
    for (long i = 0; i <= head - size + 1; i++) {
        bool blank = true;
        for (long j = 0; j < size; j++) {
            if (d[i + j] != -1) {
                blank = false;
                break;
            }
        }
        if (blank) {
            return i;
        }
    }
    return -1;
}

void part2(void) {
    static long d[MAX_DISK_SIZE];
    memcpy(d, disk, (size_t)disk_size * sizeof(long));
    long head = disk_size - 1;
    while (true) {
        long start;
        long end;
        next_file(d, &head, &start, &end);
        if (start == -1) {
            break;
        }
        long size        = end - start + 1;
        long blank_start = next_blank_start(d, head, size);
        if (blank_start == -1) {
            continue;
        }

        long id = d[start];
        for (long i = 0; i < size; i++) {
            d[blank_start + i] = id;
            d[end - i]         = -1;
        }
    }
    printf("%ld\n", checksum(d));
}

int main(void) {
    parse();
    part1(); // 6446899523367
    part2(); // 6478232739671
    return 0;
}
