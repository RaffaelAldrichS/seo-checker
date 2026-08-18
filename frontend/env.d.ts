/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Optional bearer token sent to the backend (build-time). */
  readonly VITE_API_TOKEN?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
