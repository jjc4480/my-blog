import assert from 'node:assert/strict';
import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {spawnSync} from 'node:child_process';
const dir=mkdtempSync(join(tmpdir(),'blog-ts-config-'));
try {
 writeFileSync(join(dir,'index.cts'),'export const value = 1;\n');
 const compile=module=>{
  writeFileSync(join(dir,'tsconfig.json'),JSON.stringify({compilerOptions:{module,moduleResolution:'node16',types:[],noEmit:true},files:['index.cts']}));
  return spawnSync(process.execPath,['node_modules/typescript/bin/tsc','-p',dir],{encoding:'utf8'});
 };
 const before=compile('commonjs');assert.notEqual(before.status,0);assert.match(before.stdout,/TS5110/);
 const after=compile('node16');assert.equal(after.status,0,after.stdout+after.stderr);
 console.log('PASS: commonjs/node16 fails TS5110; node16/node16 compiles');
} finally {rmSync(dir,{recursive:true,force:true});}
