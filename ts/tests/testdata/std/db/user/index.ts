// user reaches pg through store; fs is allowed in tangostd (TSV-011 is for custom code only).
import type { Store } from "../store/index.js";
import { readFileSync } from "node:fs";
import { sameDir } from "./same.js";

export type UserStore = Store;
export const read = [readFileSync, sameDir];
