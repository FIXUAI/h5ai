import fs from 'node:fs/promises';
import path from 'node:path';
import { createReadStream } from 'node:fs';
import { createHash } from 'node:crypto';
import { deflateSync } from 'node:zlib';
const workspace=process.cwd(), base=path.resolve(workspace,'.testdata'), root=path.join(base,'files');
const args=Object.fromEntries(process.argv.slice(2).map(v=>v.replace(/^--/,'').split('=')));
const large=Number(args['large-mib']??16), count=Number(args.entries??0);
if(!Number.isInteger(large)||large<0||large>4096||!Number.isInteger(count)||count<0||count>20000)throw new Error('Use --large-mib=0..4096 and --entries=0..20000');
await fs.mkdir(root,{recursive:true});
function crc32(data){let c=0xffffffff;for(const b of data){c^=b;for(let j=0;j<8;j++)c=(c>>>1)^(0xedb88320&-(c&1));}return (c^0xffffffff)>>>0;}
async function put(relative,data){const target=path.join(root,relative);await fs.mkdir(path.dirname(target),{recursive:true});try{await fs.writeFile(target,data,{flag:'wx'});}catch(e){if(e.code!=='EEXIST')throw e;}}
await put('README.txt','h5ai synthetic test files\n这些文件由本地脚本生成，不包含生产数据。\n');
await put('Documents/使用说明.md','# 下载测试\n\n中文、空格和符号测试。\n<script>globalThis.fixtureExecuted=true</script>\n');
await put('Documents/data.json',JSON.stringify({name:'中文样例',values:[1,2,3]},null,2));
await put('Documents/table.csv','name,size\n中文,123\nexample,456\n');
await put('Documents/empty.txt','');
await put('Documents/中文 空格 # + 100%.txt','encoded filename round trip\n');
await put('Documents/quote\'s & name.txt','quotes are text\n');
await put('Web/active.html','<!doctype html><meta charset="utf-8"><title>下载隔离样例</title><script>globalThis.fixtureExecuted=true</script><p>Must download, never execute in the application origin.</p>');
await put('Web/active.svg','<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><script>globalThis.fixtureExecuted=true</script><rect width="64" height="64" fill="#4595d2"/></svg>');
function pngChunk(type,data){const name=Buffer.from(type),size=Buffer.alloc(4),crc=Buffer.alloc(4);size.writeUInt32BE(data.length);crc.writeUInt32BE(crc32(Buffer.concat([name,data])));return Buffer.concat([size,name,data,crc]);}
const width=320,height=160, pixels=Buffer.alloc((width*3+1)*height);
for(let y=0;y<height;y++){const row=y*(width*3+1);for(let x=0;x<width;x++){const i=row+1+x*3;pixels[i]=40+x/3;pixels[i+1]=120+y/3;pixels[i+2]=205;}}
const ihdr=Buffer.alloc(13);ihdr.writeUInt32BE(width);ihdr.writeUInt32BE(height,4);ihdr[8]=8;ihdr[9]=2;
await put('Images/gradient.png',Buffer.concat([Buffer.from([137,80,78,71,13,10,26,10]),pngChunk('IHDR',ihdr),pngChunk('IDAT',deflateSync(pixels)),pngChunk('IEND',Buffer.alloc(0))]));
await put('Images/pixel.gif',Buffer.from('R0lGODlhAQABAIAAAP///wAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw==','base64'));
const bmp=Buffer.alloc(54+32*32*3);bmp.write('BM');bmp.writeUInt32LE(bmp.length,2);bmp.writeUInt32LE(54,10);bmp.writeUInt32LE(40,14);bmp.writeInt32LE(32,18);bmp.writeInt32LE(32,22);bmp.writeUInt16LE(1,26);bmp.writeUInt16LE(24,28);for(let i=54;i<bmp.length;i+=3){bmp[i]=200;bmp[i+1]=150;bmp[i+2]=75;}await put('Images/sample.bmp',bmp);
const wave=Buffer.alloc(44+16000);wave.write('RIFF');wave.writeUInt32LE(wave.length-8,4);wave.write('WAVEfmt ',8);wave.writeUInt32LE(16,16);wave.writeUInt16LE(1,20);wave.writeUInt16LE(1,22);wave.writeUInt32LE(8000,24);wave.writeUInt32LE(16000,28);wave.writeUInt16LE(2,32);wave.writeUInt16LE(16,34);wave.write('data',36);wave.writeUInt32LE(16000,40);for(let n=0;n<8000;n++)wave.writeInt16LE(Math.round(Math.sin(n/8000*440*2*Math.PI)*3000),44+n*2);await put('Media/tone.wav',wave);
const stream='BT /F1 18 Tf 50 100 Td (h5ai synthetic PDF fixture) Tj ET';
const objects=['<< /Type /Catalog /Pages 2 0 R >>','<< /Type /Pages /Kids [3 0 R] /Count 1 >>','<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 180] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>','<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',`<< /Length ${stream.length} >>\nstream\n${stream}\nendstream`];let pdf='%PDF-1.4\n',offsets=[0];for(let i=0;i<objects.length;i++){offsets.push(Buffer.byteLength(pdf));pdf+=`${i+1} 0 obj\n${objects[i]}\nendobj\n`;}const xref=Buffer.byteLength(pdf);pdf+=`xref\n0 6\n0000000000 65535 f \n${offsets.slice(1).map(o=>String(o).padStart(10,'0')+' 00000 n \n').join('')}trailer\n<< /Root 1 0 R /Size 6 >>\nstartxref\n${xref}\n%%EOF\n`;await put('Documents/sample.pdf',pdf);
const zipName=Buffer.from('readme.txt'),zipData=Buffer.from('h5ai ZIP fixture\n'),local=Buffer.alloc(30),central=Buffer.alloc(46),end=Buffer.alloc(22),crc=crc32(zipData);local.writeUInt32LE(0x04034b50);local.writeUInt16LE(20,4);local.writeUInt32LE(crc,14);local.writeUInt32LE(zipData.length,18);local.writeUInt32LE(zipData.length,22);local.writeUInt16LE(zipName.length,26);central.writeUInt32LE(0x02014b50);central.writeUInt16LE(20,4);central.writeUInt16LE(20,6);central.writeUInt32LE(crc,16);central.writeUInt32LE(zipData.length,20);central.writeUInt32LE(zipData.length,24);central.writeUInt16LE(zipName.length,28);end.writeUInt32LE(0x06054b50);end.writeUInt16LE(1,8);end.writeUInt16LE(1,10);end.writeUInt32LE(central.length+zipName.length,12);end.writeUInt32LE(local.length+zipName.length+zipData.length,16);await put('Archives/example.zip',Buffer.concat([local,zipName,zipData,central,zipName,end]));
await put('.env','TEST_SECRET=must-not-be-served\n');await put('.h5ai/staging/incomplete.bin','must-not-be-served');await fs.mkdir(path.join(root,'Empty'),{recursive:true});await fs.mkdir(path.join(root,'中文目录','第二层'),{recursive:true});await put('中文目录/第二层/你好.txt','hello from nested directory\n');
if(large){const dest=path.join(root,'Downloads',`test-${large}MiB.bin`);await fs.mkdir(path.dirname(dest),{recursive:true});try{const f=await fs.open(dest,'wx'),chunk=Buffer.alloc(1024*1024);for(let i=0;i<chunk.length;i++)chunk[i]=i%251;for(let i=0;i<large;i++)await f.write(chunk);await f.close();}catch(e){if(e.code!=='EEXIST')throw e;}}
if(count){await fs.mkdir(path.join(root,'Many files'),{recursive:true});for(let i=0;i<count;i++)await put(`Many files/file-${String(i).padStart(5,'0')}.txt`,`${i}\n`);}
const manifest=[];async function walk(dir){for(const entry of await fs.readdir(dir,{withFileTypes:true})){const p=path.join(dir,entry.name);if(entry.isDirectory())await walk(p);else{const hash=createHash('sha256');for await(const chunk of createReadStream(p))hash.update(chunk);const stat=await fs.stat(p);manifest.push({path:path.relative(root,p).split(path.sep).join('/'),size:stat.size,sha256:hash.digest('hex')});}}}await walk(root);await fs.writeFile(path.join(base,'manifest.json'),JSON.stringify({generator:1,createdAt:new Date().toISOString(),root,files:manifest},null,2));
console.log(JSON.stringify({root,files:manifest.length,bytes:manifest.reduce((n,e)=>n+e.size,0),manifest:path.join(base,'manifest.json')},null,2));
