import { Resvg } from "@resvg/resvg-js";
import { readFileSync, writeFileSync, mkdirSync } from "node:fs";
const svg = readFileSync(new URL("./inlet.svg", import.meta.url));
const dir = process.argv[2] || "brand/public";
mkdirSync(dir, { recursive: true });
for (const size of process.argv[2]
  ? [16, 24, 32, 48, 64, 72, 96, 128, 256, 512]
  : [32, 128]) {
  const icon = new Resvg(svg, { fitTo: { mode: "width", value: size } });
  writeFileSync(dir + "/icon_" + size + ".png", icon.render().asPng());
}
