#!/usr/bin/env node
"use strict";

// Runs the agyuse binary from the platform package npm installed alongside this one.
const { spawnSync } = require("child_process");

const platformPackage = `agyuse-${process.platform}-${process.arch}`;
const exe = process.platform === "win32" ? "agyuse.exe" : "agyuse";

let binary;
try {
  binary = require.resolve(`${platformPackage}/bin/${exe}`);
} catch {
  console.error(
    `agyuse: ${platformPackage} is not installed. agyuse supports macOS, Linux and Windows on x64 and arm64; ` +
      "reinstall without --omit=optional or --no-optional."
  );
  process.exit(1);
}

const result = spawnSync(binary, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error(`agyuse: ${result.error.message}`);
  process.exit(1);
}
if (result.signal) {
  process.kill(process.pid, result.signal);
}
process.exit(result.status ?? 1);
