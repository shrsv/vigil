// Renders the PNG variants from the SVG masters in assets/brand.
// Usage: node scripts/render-brand.js [chromium-path]  (needs `npm i playwright`)
const fs = require("fs");
const path = require("path");
const { chromium } = require("playwright");

const root = path.join(__dirname, "..");
const brand = path.join(root, "assets/brand");

(async () => {
  const browser = await chromium.launch(process.argv[2] ? { executablePath: process.argv[2] } : {});
  const page = await browser.newPage();
  const render = async (svg, width, height, out) => {
    await page.setViewportSize({ width, height });
    const data = fs.readFileSync(path.join(brand, svg)).toString("base64");
    await page.setContent(`<body style="margin:0"><img width="${width}" height="${height}" src="data:image/svg+xml;base64,${data}">`);
    await page.screenshot({ path: out, omitBackground: true });
  };
  fs.mkdirSync(path.join(brand, "png"), { recursive: true });
  for (const size of [16, 32, 48, 64, 128, 256, 512, 1024]) {
    await render("vigil-icon.svg", size, size, path.join(brand, "png", `vigil-${size}.png`));
  }
  await render("vigil-wordmark.svg", 1044, 512, path.join(brand, "png", "vigil-wordmark.png"));
  await render("vigil-wordmark-dark.svg", 1044, 512, path.join(brand, "png", "vigil-wordmark-dark.png"));
  await render("vigil-icon.svg", 1024, 1024, path.join(root, "build/appicon.png"));
  await browser.close();
})();
