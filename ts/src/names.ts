// Import lists and the fixed message endings of the target rules.

/**
 * dbPackages are the SQL database access packages tangstd may not import
 * (TSV-012), each with its sub-paths: the list of tangstd/ts
 * tests/no-db.test.ts, the TypeScript counterparts of database/sql, pgx and
 * lib/pq.
 */
export const dbPackages = ["pg", "pg-pool", "postgres", "mysql", "mysql2", "sqlite3", "better-sqlite3", "node:sqlite"];

/** isDBImport reports whether spec is one of dbPackages or below one (whole path segments). */
export function isDBImport(spec: string): boolean {
  return dbPackages.some((p) => spec === p || spec.startsWith(p + "/"));
}

/**
 * ioBuiltins are the Node built-in modules a custom function may not import
 * (TSV-011), written with or without the node: prefix and with their
 * sub-paths: files (fs, fs/promises), processes (child_process, cluster),
 * the network (net, tls, dgram, dns, http, https, http2) and the built-in
 * SQL database (sqlite). The rest of Node (path, url, crypto, util, ...)
 * computes on values and stays allowed.
 */
export const ioBuiltins = ["fs", "child_process", "cluster", "net", "tls", "dgram", "dns", "http", "https", "http2", "sqlite"];

/**
 * ioPackages are the npm packages a custom function may not import
 * (TSV-011), with their sub-paths: the SQL drivers of dbPackages, HTTP,
 * gRPC and mail clients (the counterparts of net/http, grpc, net/smtp),
 * Redis clients and the AWS SDKs.
 */
export const ioPackages = [
  "pg", "pg-pool", "postgres", "mysql", "mysql2", "sqlite3", "better-sqlite3",
  "axios", "node-fetch", "undici", "@grpc/grpc-js", "nodemailer",
  "redis", "ioredis", "@aws-sdk", "aws-sdk",
];

function underPath(spec: string, list: string[]): boolean {
  return list.some((p) => spec === p || spec.startsWith(p + "/"));
}

/** isIOImport reports whether a custom function may not import spec. */
export function isIOImport(spec: string): boolean {
  const builtin = spec.startsWith("node:") ? spec.slice("node:".length) : spec;
  return underPath(builtin, ioBuiltins) || underPath(spec, ioPackages);
}

/** ioRoute is the way out every TSV-011 message ends with. */
export const ioRoute =
  "a custom function only computes on the values it receives: read and write the database through a model, call an external API through a yongl import client, and use files, sessions, caches and the like through tangstd functions, all called from TANGDOWN";

/** dbRoute is the way out every TSV-012 and TSV-013 message ends with. */
export const dbRoute = "tangstd does not access a database: the database belongs to yongol models called by TANGDOWN documents";

/**
 * dbContractSigns are the independent signs that an interface.yaml makes a
 * package's injected store a SQL database (TSV-013), each with the reason
 * the message names: the checks of tangstd/ts tests/no-db.test.ts and of
 * the Go checker.
 */
export const dbContractSigns: { re: RegExp; reason: string }[] = [
  { re: /^\s*-?\s*query:/m, reason: "a SQL port (ports[].query)" },
  { re: /^\s*canonical_(ddl|queries):/m, reason: "canonical_ddl or canonical_queries" },
  { re: /\b(create|alter|drop)\s+(table|index)\b/i, reason: "a DDL statement" },
  { re: /\binsert\s+into\b|\bdelete\s+from\b|\bupdate\s+\w+\s+set\b|\bselect\b.+?\bfrom\b/i, reason: "a SQL query statement" },
  { re: /postgres/i, reason: "a postgres implementation contract" },
];
