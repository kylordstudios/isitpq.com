/** The latest entry model (schema version `LATEST`). Pages only see this shape. */

export type AspectType = "key-exchange" | "authentication" | "signatures" | "encryption";
export type Status = "supported" | "partial" | "planned" | "none" | "unknown" | "not-applicable";

export interface Source {
  title?: string;
  url: string;
}

export interface HistoryEvent {
  version?: string;
  date?: string;
  note: string;
}

export interface Aspect {
  type: AspectType;
  status: Status;
  default?: boolean;
  since?: string;
  since_date?: string;
  algorithms?: string[];
  conditions?: string;
  notes?: string;
  history?: HistoryEvent[];
  sources?: Source[];
}

export interface Component {
  id: string;
  name: string;
  description?: string;
  aspects: Aspect[];
}

export interface EntryData {
  schema_version: number;
  name: string;
  kind: string;
  vendor?: string;
  homepage: string;
  summary?: string;
  aliases?: string[];
  depends_on?: string[];
  last_verified: string;
  components: Component[];
}

export interface Entry {
  slug: string;
  /** Path of the YAML file, relative to the repository root. */
  file: string;
  /** The schema_version the file declares, before migration. */
  sourceVersion: number;
  data: EntryData;
}
