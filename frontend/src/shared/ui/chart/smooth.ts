export type Point = readonly [x: number, y: number];

// A monotone cubic: one segment per pair of points, never above or below the two it joins.
export function smooth(points: readonly Point[]): string[] {
  const slopes = points.slice(1).map(([x1, y1], i) => {
    const [x0, y0] = points[i]!;
    // Two sessions on one day are joined by a vertical line.
    return x1 === x0 ? 0 : (y1 - y0) / (x1 - x0);
  });
  const tangent = (i: number) => {
    const before = slopes[i - 1] ?? slopes[i]!;
    const after = slopes[i] ?? before;
    return before * after <= 0
      ? 0
      : (2 * before * after) / (before + after);
  };
  return points.slice(1).map(([x1, y1], i) => {
    const [x0, y0] = points[i]!;
    const third = (x1 - x0) / 3;
    const start = `${x0 + third},${y0 + third * tangent(i)}`;
    const end = `${x1 - third},${y1 - third * tangent(i + 1)}`;
    return `C${start} ${end} ${x1},${y1}`;
  });
}
