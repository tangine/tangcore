/* 한글 */ import { readFileSync } from "node:fs";
import { writeFile } from "fs/promises";
import { join } from "node:path";
import axios from "axios";
import * as s3 from "@aws-sdk/client-s3";
import type { Context } from "toulmin";
export { request } from "http";
import net = require("node:net");

export async function load(ctx: Context): Promise<unknown> {
  const pg = await import("pg");
  const cp = require("child_process");
  return [readFileSync, writeFile, join, axios, s3, net, pg, cp, ctx];
}
