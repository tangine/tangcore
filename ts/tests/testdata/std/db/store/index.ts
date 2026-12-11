import { Pool } from "pg";
import type { Client } from "mysql2/promise";

export type Store = Pool | Client;
