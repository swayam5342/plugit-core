// Serves the tutorial's spec as a static download, from the one tested copy.
import { copyFileSync, mkdirSync } from 'node:fs';

mkdirSync(new URL('../public/', import.meta.url), { recursive: true });
copyFileSync(
  new URL('../../testdata/specs/petstore3.json', import.meta.url),
  new URL('../public/petstore3.json', import.meta.url),
);
