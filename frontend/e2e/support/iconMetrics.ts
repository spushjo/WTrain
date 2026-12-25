/** How an icon is drawn, in percent of its grid, so icons on 20, 24 and 28 px grids compare. */
export interface IconMetrics {
  /** Left, top, right and bottom edge of the ink. */
  ink: [number, number, number, number];
  /** The median thickness of the ink. */
  stroke: number;
}

/** Runs in the page, so it must not use anything outside its own body. Takes a <symbol>'s markup. */
export async function iconMetrics(symbol: string): Promise<IconMetrics> {
  const size = 480;
  const image = new Image();
  const svg = symbol
    .replace(
      /^<symbol/,
      `<svg width="${size}" height="${size}"${symbol.includes("xmlns=") ? "" : ' xmlns="http://www.w3.org/2000/svg"'}`,
    )
    .replace(/<\/symbol>\s*$/, "</svg>");
  image.src = `data:image/svg+xml,${encodeURIComponent(svg)}`;
  await image.decode();
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = size;
  const context = canvas.getContext("2d")!;
  context.drawImage(image, 0, 0);
  const { data } = context.getImageData(0, 0, size, size);
  const inked = (x: number, y: number) =>
    x >= 0 &&
    y >= 0 &&
    x < size &&
    y < size &&
    data[(y * size + x) * 4 + 3] > 127;
  // How far the ink reaches from a pixel in one direction.
  const reach = (x: number, y: number, dx: number, dy: number) => {
    let n = 0;
    while (inked(x + dx * (n + 1), y + dy * (n + 1))) n++;
    return n;
  };
  const edges = [size, size, 0, 0];
  const thickness: number[] = [];
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      if (!inked(x, y)) continue;
      edges[0] = Math.min(edges[0], x);
      edges[1] = Math.min(edges[1], y);
      edges[2] = Math.max(edges[2], x + 1);
      edges[3] = Math.max(edges[3], y + 1);
      if (x % 4 || y % 4) continue;
      const across = [
        [1, 0, 1],
        [0, 1, 1],
        [1, 1, Math.SQRT2],
        [1, -1, Math.SQRT2],
      ].map(
        ([dx, dy, step]) =>
          (reach(x, y, dx, dy) + reach(x, y, -dx, -dy) + 1) * step,
      );
      thickness.push(Math.min(...across));
    }
  }
  thickness.sort((a, b) => a - b);
  const percent = (n: number) => Math.round((n / size) * 1000) / 10;
  return {
    ink: edges.map(percent) as IconMetrics["ink"],
    stroke: percent(thickness[thickness.length >> 1]),
  };
}
