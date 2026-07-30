import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const packageJsonPath = path.join(__dirname, '../frontend/package.json');
const mainGoPath = path.join(__dirname, '../backend/main.go');
const mainTestGoPath = path.join(__dirname, '../backend/main_test.go');

try {
  const pkg = JSON.parse(fs.readFileSync(packageJsonPath, 'utf8'));
  const version = pkg.version;

  let mainGo = fs.readFileSync(mainGoPath, 'utf8');
  mainGo = mainGo.replace(/const AppVersion = "[^"]+"/, `const AppVersion = "${version}"`);
  fs.writeFileSync(mainGoPath, mainGo);

  let mainTestGo = fs.readFileSync(mainTestGoPath, 'utf8');
  mainTestGo = mainTestGo.replace(/expected := "[^"]+"/, `expected := "${version}"`);
  fs.writeFileSync(mainTestGoPath, mainTestGo);

  console.log(`✅ Synced version ${version} to backend/main.go and backend/main_test.go`);
} catch (e) {
  console.error('❌ Failed to sync version:', e);
  process.exit(1);
}
