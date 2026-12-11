// A test file is not read: its imports and functions do not count.
import { readFileSync } from "node:fs";

export function Unregistered(): string {
  return readFileSync("x", "utf8");
}
