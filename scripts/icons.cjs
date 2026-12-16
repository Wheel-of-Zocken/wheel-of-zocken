// Refresh the packaged native icons from the same vector as the desktop UI.
// Run with Node and rsvg-convert on PATH. No icon tooling is needed at build time.
const { execFileSync } = require("node:child_process");
const { writeFileSync } = require("node:fs");
const path = require("node:path");
const png = (size) =>
  execFileSync("rsvg-convert", [
    "-w",
    String(size),
    path.join(__dirname, "../ui/mark.svg"),
  ]);
const write = (name, data) => writeFileSync(path.join(__dirname, name), data);
write("tray.png", png(64));

const chunks = [128, 256, 512, 1024].map((size, i) => {
  const data = png(size),
    header = Buffer.alloc(8);
  header.write(["ic07", "ic08", "ic09", "ic10"][i]);
  header.writeUInt32BE(data.length + 8, 4);
  return Buffer.concat([header, data]);
});
const icns = Buffer.concat([Buffer.from("icns0000"), ...chunks]);
icns.writeUInt32BE(icns.length, 4);
write("mark.icns", icns);

const sizes = [16, 24, 32, 48, 64, 128, 256];
const ico = Buffer.alloc(6 + 16 * sizes.length);
ico.writeUInt16LE(1, 2);
ico.writeUInt16LE(sizes.length, 4);
let offset = ico.length;
const images = sizes.map((size, index) => {
  const data = png(size),
    entry = 6 + index * 16;
  ico[entry] = ico[entry + 1] = size % 256;
  ico.writeUInt16LE(1, entry + 4);
  ico.writeUInt16LE(32, entry + 6);
  ico.writeUInt32LE(data.length, entry + 8);
  ico.writeUInt32LE(offset, entry + 12);
  offset += data.length;
  return data;
});
write("mark.ico", Buffer.concat([ico, ...images]));
