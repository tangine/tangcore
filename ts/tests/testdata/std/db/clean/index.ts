// pg-format and node:path are not database access packages.
import format from "pg-format";
import { join } from "node:path";

export const parts = [format, join];
