import fs from "fs";
import path from "path";

const outDir = path.resolve(process.cwd(), "docs/screenshots");
fs.mkdirSync(outDir, { recursive: true });

const screens = [
  "overview",
  "containers",
  "images",
  "volumes",
  "logs",
  "exec",
  "environment",
  "maintenance",
  "settings"
];

function svgTemplate(title) {
  return `<?xml version="1.0" encoding="UTF-8"?>
<svg width="1280" height="800" viewBox="0 0 1280 800" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="bg" x1="0" x2="1" y1="0" y2="1">
      <stop offset="0%" stop-color="#f8f9fb"/>
      <stop offset="100%" stop-color="#eef1f5"/>
    </linearGradient>
  </defs>
  <rect width="1280" height="800" fill="url(#bg)"/>
  <rect x="0" y="0" width="220" height="800" fill="#101820"/>
  <rect x="260" y="80" width="960" height="640" rx="18" fill="#ffffff"/>
  <rect x="260" y="120" width="360" height="36" rx="8" fill="#e3e9f8"/>
  <rect x="640" y="120" width="160" height="36" rx="8" fill="#2d6cdf"/>
  <rect x="260" y="200" width="920" height="120" rx="12" fill="#f4f6fb"/>
  <rect x="260" y="340" width="920" height="120" rx="12" fill="#f4f6fb"/>
  <rect x="260" y="480" width="920" height="200" rx="12" fill="#f4f6fb"/>
  <text x="260" y="60" font-family="IBM Plex Sans, Arial" font-size="28" fill="#0d1b2a">${title}</text>
  <text x="290" y="260" font-family="IBM Plex Sans, Arial" font-size="16" fill="#4a5565">Primary content panel</text>
  <text x="290" y="400" font-family="IBM Plex Sans, Arial" font-size="16" fill="#4a5565">Secondary content panel</text>
  <text x="290" y="540" font-family="IBM Plex Sans, Arial" font-size="16" fill="#4a5565">Details table / list</text>
</svg>`;
}

for (const screen of screens) {
  const title = `Container Desktop · ${screen[0].toUpperCase()}${screen.slice(1)}`;
  const filePath = path.join(outDir, `${screen}.svg`);
  fs.writeFileSync(filePath, svgTemplate(title), "utf8");
}

console.log(`Generated ${screens.length} screenshots in ${outDir}`);
