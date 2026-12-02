import fs from 'node:fs/promises';
import path from 'node:path';
const workspace=await fs.realpath(process.cwd());
const parent=await fs.realpath('internal/server');
if(parent!==path.join(workspace,'internal','server'))throw new Error('Refusing to clean generated assets outside the workspace');
const target=path.join(parent,'assets');
try{if((await fs.lstat(target)).isSymbolicLink())throw new Error('Generated assets path is a symlink');}catch(e){if(e.code!=='ENOENT')throw e;}
await fs.rm(target,{recursive:true,force:true});
await fs.cp('web/dist',target,{recursive:true});
console.log('Embedded frontend refreshed from web/dist');
