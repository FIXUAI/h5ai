import fs from 'node:fs/promises';
import path from 'node:path';
import { spawn, execFile } from 'node:child_process';
import { promisify } from 'node:util';
import assert from 'node:assert/strict';
const execute=promisify(execFile),base='http://127.0.0.1:25025',root=path.resolve('.testdata/files'),directory=path.join(root,'Load 10000');await fs.mkdir(directory,{recursive:true});
for(let i=0;i<10000;i+=50)await Promise.all(Array.from({length:Math.min(50,10000-i)},(_,j)=>fs.writeFile(path.join(directory,`file-${String(i+j).padStart(5,'0')}.txt`),'fixture\n',{flag:'wx'}).catch(e=>{if(e.code!=='EEXIST')throw e})));
const exe=path.resolve('artifacts',process.platform==='win32'?'h5ai-windows-amd64.exe':'h5ai-linux-amd64'),child=spawn(exe,['--root',root,'--origin',base],{stdio:['ignore','ignore','pipe'],windowsHide:true});let stderr='';child.stderr.on('data',b=>stderr+=b);
async function memory(){if(process.platform==='win32'){const {stdout}=await execute('powershell.exe',['-NoProfile','-NonInteractive','-Command',`Get-Process -Id ${child.pid} | Select-Object WorkingSet64,PeakWorkingSet64 | ConvertTo-Json`],{windowsHide:true});const p=JSON.parse(stdout);return {rss:p.WorkingSet64,peak:p.PeakWorkingSet64};}const s=await fs.readFile(`/proc/${child.pid}/status`,'utf8');return {rss:Number(s.match(/VmRSS:\s+(\d+)/)?.[1])*1024,peak:Number(s.match(/VmHWM:\s+(\d+)/)?.[1])*1024};}
try{
 let ready=false;for(let i=0;i<80;i++){if(child.exitCode!==null)throw new Error(stderr);try{if((await fetch(base+'/healthz')).ok){ready=true;break}}catch{}await new Promise(r=>setTimeout(r,100));}assert(ready);
 const idle=await memory(),started=performance.now(),listing=await fetch(base+'/api/v1/list?'+new URLSearchParams({path:'/Load 10000/',limit:'100'}));assert.equal(listing.status,200);const data=await listing.json(),listingMs=performance.now()-started;assert.equal(data.total,10000);assert.equal(data.entries.length,100);
 const transferStart=performance.now(),sizes=await Promise.all(Array.from({length:8},async()=>{const response=await fetch(base+'/Downloads/test-16MiB.bin');assert.equal(response.status,200);let size=0;for await(const chunk of response.body)size+=chunk.length;assert.equal(size,16*1024*1024);return size;}));
 const after=await memory(),report={platform:process.platform,architecture:process.arch,concurrentTransfers:8,bytes:sizes.reduce((n,v)=>n+v,0),transferMs:performance.now()-transferStart,directoryEntries:10000,returnedEntries:100,directoryMs:listingMs,idleRSS:idle.rss,observedPeakRSS:after.peak,note:'Local process RSS only; this is not a Debian VPS performance result.'};await fs.writeFile('artifacts/load-results.json',JSON.stringify(report,null,2));console.log(JSON.stringify(report,null,2));
}finally{child.kill();await new Promise(r=>child.once('close',r));}
