// Original pixel art. Run "node scripts/pixels.mjs" to regenerate the static assets.
import { PNG } from 'pngjs'
import { writeFileSync } from 'node:fs'
let canvas, seed=841
const create=(width,height)=>canvas=new PNG({width,height})
const save=name=>writeFileSync('public/'+name+'.png',PNG.sync.write(canvas))
const rand=n=>Math.floor(((seed=(seed*16807)%2147483647)/2147483647)*n)
function box(x,y,w,h,color){
  const hex=parseInt(color,16)
  for(let j=y;j<y+h;j++) for(let i=x;i<x+w;i++){
    if(i<0||j<0||i>=canvas.width||j>=canvas.height)continue
    canvas.data.writeUInt32BE(hex*256+255,4*(j*canvas.width+i))
  }
}
function rounded(x,y,w,h,r,c){
  for(let i=0;i<h;i++){
    let dy=Math.max(r-i-1,0,i+r-h)
    let cut=Math.round(r-Math.sqrt(r*r-dy*dy))
    box(x+cut,y+i,w-2*cut,1,c)
  }
}
function sparkle(x,y,c){
  box(x,y-4,1,9,c); box(x-3,y,7,1,c);box(x-1,y-1,3,3,c)
}
create(560,235)
function cloud(x,y,s){
  for(const [d,c] of [[3,'d8f3ff'],[0,'ffffff']]){
    for(const [offset,w,h] of [[-18,14,4],[-13,15,8],[-6,14,13],[4,12,7],[10,12,3]]){
      const r=Math.floor(Math.min(w/2,h)*s)
      rounded(x+offset*s,y-h*s+d,w*s,h*s+r,r,c)
    }
    box(x-22*s,y,45*s,2*s,c)
    box(x-18*s,y+2*s,37*s,2*s,c)
    box(x-12*s,y+4*s,22*s,2*s,c)
  }
}
cloud(341,109,2);cloud(529,69,3);cloud(-15,133,2);cloud(288,59,1)
for(const [x,y] of [[315,153],[514,108],[50,163],[465,70],[412,33],[260,171]])cloud(x,y,1)
function ridge(y,amplitude,period,phase,c,noise){
  let drift=0
  for(let x=0;x<560;x++){
    drift=Math.max(-noise,Math.min(noise,drift+(rand(3)-1)))
    const top=Math.round(y+amplitude*Math.sin(x/period+phase)+drift)
    box(x,top,1,235-top,c)
  }
}
ridge(191,13,29,3,'acdbf6',4)
ridge(198,12,43,2,'79bfe8',4)
ridge(207,10,46,5,'479cd3',3)
function pine(x,y,h,c){
  for(let i=0;i<h;i++){
    let half=Math.floor(i*.21+(i%5)*.28)
    box(x-half,y-h+i,half*2+1,1,c)
  }
}
for(let i=0;i<190;i++){
  let x=rand(560)
  pine(x,216,rand(11)+5+Math.floor(8*Math.cos(x/43)), '368ab5')
}
ridge(214,8,60,0,'50b997',2)
for(let i=0;i<90;i++){
  let x=rand(560)
  pine(x,228,rand(18)+4,'229185')
}
for(let x of [0,11,18,547,558,526,33,490,500]) pine(x,224,rand(30)+28,'127274')
for(let x=0;x<560;x++){
 const y=Math.floor(213+8*Math.sin(x/45-2)+2*Math.sin(x/19))
 box(x,y,1,235-y,'62bd69')
 box(x,y,1,5+rand(5),'9fd959')
 box(x,y,1,1+rand(2),'d7ed6c')
 if(rand(3)==1)box(x,y-rand(3),1,3,'badf59')
 for(let i=0;i<3;i++){
   const j=y+rand(26)+4
   box(x,j,rand(4)+1,1,['56b263','70cb66','a8e261'][i])
 }
 if(rand(12)==1){
   const j=y+rand(20)+2
   box(x,j,1,5,'298764')
   box(x-1,j+2,1,1,'298764')
   box(x-1,j,3,1,'ffffff')
   box(x,j-1,1,3,'ffffff')
   box(x,j,1,1,'ffac1c')
 }
}
save('meadow')
const dark='182442', shadow='63729a', white='fffef2', base='ede7d7', gray='b6bad1'
create(128,116)
for(const [x,y] of [[10,46],[105,15],[118,77],[22,15],[5,88]])sparkle(x,y,'ffffff')
for(const [x,y] of [[16,53],[94,7],[110,85]])sparkle(x,y,'ffba2d')
// CRT stand, case and bezel
rounded(32,80,66,14,4,dark);box(35,82,60,9,gray);box(39,88,42,3,white)
rounded(16,17,96,70,9,dark);rounded(18,19,92,66,8,shadow)
rounded(18,19,91,61,8,gray);rounded(18,19,89,57,8,base)
rounded(18,19,80,66,8,dark);rounded(18,19,78,66,8,white)
rounded(20,22,76,63,6,gray);rounded(20,22,74,60,6,base)
for(let x=99;x<=107;x+=3)box(x,58,1,13,shadow)
rounded(24,25,66,48,6,dark);rounded(26,27,63,44,5,shadow)
rounded(28,30,61,41,5,dark);rounded(30,32,57,36,4,'243659')
box(33,32,48,1,'425274');box(31,34,1,12,'425274')
for(let x of [44,70])rounded(x,42,5,10,2,'a0ffcb')
for(let x of [37,77])box(x,54,6,3,'ff9786')
for(let [x,y,w] of [[52,54,2],[64,54,2],[54,56,2],[62,56,2],[56,58,6]])box(x,y,w,2,'a0ffcb')
box(27,76,20,2,shadow)
box(78,75,9,5,dark);box(80,76,5,3,'82efac')
// Keyboard
for(let j=0;j<13;j++){
  const dx=Math.floor(j*.7)
  box(20-dx,93+j,74+dx*2,4,dark)
}
for(let j=0;j<13;j++){
  const dx=Math.floor(j*.7)
  box(22-dx,94+j,70+dx*2,2,j>10?shadow:base)
  if(j%3)for(let x=23-dx;x<88+dx;x+=6)box(x,94+j,j===10&&x===40?22:5,1,j%3===1?white:gray)
}
save('buddy')
create(32,32)
rounded(0,0,32,32,6,'1656df')
for(let i=0;i<7;i++)box(7+i,8+i,4,3,'ffffff')
for(let i=0;i<7;i++)box(7+i,20-i,4,3,'ffffff')
box(17,20,9,3,'ffffff')
save('mark')
