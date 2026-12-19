'use strict';
(function () {
// Procedural cinematic artwork: returns an SVG string (viewBox 1600x900)
function R(seed){let s=seed*9301+49297;return()=>((s=(s*16807)%2147483647)/2147483647)}
function ridge(r,y,amp,step,col,extra=""){let p=`M0 900 L0 ${y}`;for(let x=0;x<=1600;x+=step){p+=` L${x} ${(y-r()*amp).toFixed(0)}`}return `<path d="${p} L1600 900Z" fill="${col}" ${extra}/>`}
function stars(r,n,ymax,op=1){let o="";for(let i=0;i<n;i++)o+=`<circle cx="${(r()*1600).toFixed(0)}" cy="${(r()*ymax).toFixed(0)}" r="${(.5+r()*1.3).toFixed(1)}" fill="#fff" opacity="${(.25+r()*.75)*op}"/>`;return o}
function pines(r,base,h,col,n){let o="";for(let i=0;i<n;i++){const x=r()*1650-25,hh=h*(.55+r()*.6),w=hh*.28;o+=`<path d="M${x} ${base} L${x-w} ${base} L${x-w*.55} ${base-hh*.35} L${x-w*.8} ${base-hh*.35} L${x-w*.35} ${base-hh*.65} L${x-w*.6} ${base-hh*.65} L${x} ${base-hh} L${x+w*.6} ${base-hh*.65} L${x+w*.35} ${base-hh*.65} L${x+w*.8} ${base-hh*.35} L${x+w*.55} ${base-hh*.35} L${x+w} ${base}Z" fill="${col}"/>`}return o}
const SC={
aurora(n,r){return `<rect width="1600" height="900" fill="url(#sk${n})"/>${stars(r,170,520)}
<g filter="url(#bl${n})" opacity=".8"><path d="M-50 330 C250 90 560 420 860 230 S1400 110 1700 300 L1700 470 C1380 360 1060 560 740 440 S240 360 -50 500Z" fill="url(#au${n})"/><path d="M-50 450 C300 280 600 520 900 380 S1400 300 1700 430 L1700 520 C1300 470 1000 640 700 540 S200 520 -50 600Z" fill="url(#av${n})" opacity=".7"/></g>
${ridge(r,560,110,50,"#0d2b3d")}<g opacity=".5"><rect y="560" width="1600" height="120" fill="url(#fg${n})"/></g>${ridge(r,650,90,40,"#08202e")}${ridge(r,740,70,30,"#030f18")}
<rect x="860" y="716" width="46" height="30" fill="#02080e"/><path d="M852 716 L883 692 L914 716Z" fill="#02080e"/><rect x="872" y="724" width="10" height="12" fill="#ffc46b"/><circle cx="877" cy="730" r="40" fill="#ffb347" opacity=".25" filter="url(#bl${n})"/>`},
harbor(n,r){let sea="";for(let i=0;i<16;i++){const w=60+i*i*3.2,y=640+i*17;sea+=`<rect x="${800-w/2}" y="${y}" width="${w}" height="${3+i*.25}" rx="2" fill="#ffe2a8" opacity="${.75-i*.04}"/>`}
return `<rect width="1600" height="900" fill="url(#sk${n})"/><ellipse cx="460" cy="300" rx="320" ry="40" fill="#5b2a7a" opacity=".5" filter="url(#bl${n})"/><ellipse cx="1180" cy="230" rx="360" ry="34" fill="#7a2e6e" opacity=".5" filter="url(#bl${n})"/>
<circle cx="800" cy="560" r="300" fill="#ff9a4d" opacity=".5" filter="url(#bl${n})"/><circle cx="800" cy="560" r="92" fill="#fff0c4"/>
<rect y="600" width="1600" height="300" fill="url(#sea${n})"/>${sea}
<path d="M1000 640 L1010 400 L1050 400 L1060 640Z" fill="#0a0715"/><rect x="1004" y="440" width="52" height="14" fill="#f4e6c8" opacity=".15"/><rect x="990" y="388" width="80" height="14" fill="#0a0715"/><rect x="1008" y="352" width="44" height="38" fill="#ffe9a8"/><circle cx="1030" cy="371" r="70" fill="#ffd36b" opacity=".6" filter="url(#bl${n})"/><path d="M1008 366 L-60 280 L-60 470Z" fill="#ffe9a8" opacity=".16"/><path d="M1002 352 L1030 322 L1058 352Z" fill="#0a0715"/>
<path d="M880 900 L900 760 Q1000 700 1100 690 L1250 640 L1330 660 L1400 620 L1600 640 L1600 900Z" fill="#06040f"/>
<path d="M470 640 L560 640 L540 662 L490 662Z" fill="#0a0715"/><rect x="514" y="590" width="3" height="50" fill="#0a0715"/><path d="M518 594 L548 636 L518 636Z" fill="#0a0715"/>`},
dunes(n,r){return `<rect width="1600" height="900" fill="url(#sk${n})"/><circle cx="860" cy="500" r="320" fill="#ff8a3d" opacity=".45" filter="url(#bl${n})"/><circle cx="860" cy="500" r="126" fill="#ffeab8"/>
<path d="M0 640 C300 560 520 640 800 600 S1300 540 1600 620 L1600 900 L0 900Z" fill="#9a3412"/><path d="M0 720 C260 640 560 760 900 690 S1400 650 1600 720 L1600 900 L0 900Z" fill="#6b210e"/><path d="M0 800 C300 740 600 840 980 780 S1400 760 1600 810 L1600 900 L0 900Z" fill="#32100a"/>
<path d="M0 640 C300 560 520 640 800 600 S1300 540 1600 620" fill="none" stroke="#ffb15c" stroke-width="3" opacity=".6"/><path d="M0 720 C260 640 560 760 900 690 S1400 650 1600 720" fill="none" stroke="#ff9a4d" stroke-width="3" opacity=".5"/>
<g fill="#120504"><circle cx="720" cy="690" r="7"/><path d="M712 697 L728 697 L732 736 L708 736Z"/><rect x="709" y="736" width="6" height="22"/><rect x="725" y="736" width="6" height="22"/><rect x="733" y="700" width="2" height="60"/></g>
<g stroke="#2a0d08" stroke-width="3" fill="none"><path d="M1100 330 q12 -14 24 0 q12 -14 24 0"/><path d="M1190 280 q9 -10 18 0 q9 -10 18 0"/></g>`},
city(n,r){let b="";const col=["#1b0b3d","#120629","#0a031a"];for(let L=0;L<3;L++){let x=-20;while(x<1620){const w=50+r()*90,h=(160+L*0)+r()*(260-L*40)+ (2-L)*60;b+=`<rect x="${x}" y="${(790-h-L*0).toFixed(0)}" width="${w.toFixed(0)}" height="${(h+120).toFixed(0)}" fill="${col[L]}"/>`;if(L>0)for(let wy=790-h+14;wy<780;wy+=22)for(let wx=x+8;wx<x+w-10;wx+=16)if(r()>.62)b+=`<rect x="${wx.toFixed(0)}" y="${wy.toFixed(0)}" width="6" height="9" fill="${["#ffd36b","#5de3ff","#ff5fb0"][Math.floor(r()*3)]}" opacity="${(.4+r()*.6).toFixed(2)}"/>`;x+=w+4}}
let rain="";for(let i=0;i<150;i++){const x=r()*1700,y=r()*900;rain+=`<path d="M${x.toFixed(0)} ${y.toFixed(0)} l-10 40" stroke="#cfe7ff" stroke-width="1" opacity="${(.08+r()*.2).toFixed(2)}"/>`}
return `<rect width="1600" height="900" fill="url(#sk${n})"/><circle cx="1050" cy="250" r="260" fill="#ff7ac2" opacity=".28" filter="url(#bl${n})"/><circle cx="1050" cy="250" r="74" fill="#ffe3f4"/>${stars(r,60,360,.6)}${b}
<rect y="770" width="1600" height="130" fill="url(#wet${n})"/><g filter="url(#bl${n})" opacity=".85"><rect x="560" y="780" width="26" height="120" fill="#ff3fa4"/><rect x="900" y="780" width="22" height="120" fill="#35e0ff"/><rect x="1180" y="780" width="30" height="120" fill="#ff3fa4" opacity=".7"/></g>${rain}`},
forest(n,r){return `<rect width="1600" height="900" fill="url(#sk${n})"/><g opacity=".12" fill="#e9fff2"><path d="M1180 -40 L560 900 L760 900Z"/><path d="M1180 -40 L860 900 L1000 900Z"/><path d="M1180 -40 L1120 900 L1260 900Z"/></g><circle cx="1180" cy="40" r="200" fill="#d9ffd0" opacity=".35" filter="url(#bl${n})"/>
${pines(r,640,300,"#1c4d45",26)}<rect y="520" width="1600" height="240" fill="url(#fg${n})" opacity=".7"/>${pines(r,720,380,"#0e332f",20)}<rect y="600" width="1600" height="240" fill="url(#fg${n})" opacity=".6"/>${pines(r,860,520,"#06191a",15)}<rect y="760" width="1600" height="140" fill="#031011"/>
${Array.from({length:40},()=>`<circle cx="${(r()*1600).toFixed(0)}" cy="${(300+r()*420).toFixed(0)}" r="${(1+r()*2).toFixed(1)}" fill="#c8ffb0" opacity="${(.3+r()*.6).toFixed(2)}"/>`).join("")}`},
tide(n,r){let w="";const cols=["#12408a","#0d3170","#082456","#041638","#020b22"];for(let i=0;i<5;i++){const y=560+i*72;let p=`M0 900 L0 ${y}`;for(let x=0;x<=1600;x+=40)p+=` L${x} ${(y+Math.sin(x/90+i*1.7)*(10+i*3)).toFixed(0)}`;w+=`<path d="${p} L1600 900Z" fill="${cols[i]}"/>`}
let g="";for(let i=0;i<14;i++){const y=575+i*18;g+=`<rect x="${700-i*8-30}" y="${y}" width="${100+i*16}" height="3" rx="2" fill="#dbe9ff" opacity="${(.7-i*.045).toFixed(2)}"/>`}
return `<rect width="1600" height="900" fill="url(#sk${n})"/>${stars(r,120,420,.8)}<circle cx="760" cy="300" r="320" fill="#6fa4ff" opacity=".3" filter="url(#bl${n})"/><circle cx="760" cy="300" r="150" fill="#eaf2ff"/><g fill="#c5d6f2" opacity=".55"><circle cx="710" cy="260" r="26"/><circle cx="820" cy="350" r="34"/><circle cx="790" cy="236" r="14"/><circle cx="700" cy="350" r="18"/></g>${w}${g}
<g fill="#02081a"><path d="M1180 700 L1300 700 L1280 724 L1200 724Z"/><rect x="1238" y="610" width="4" height="90"/><path d="M1244 614 L1290 692 L1244 692Z"/><path d="M1234 624 L1200 692 L1234 692Z"/></g>`},
space(n,r){return `<rect width="1600" height="900" fill="url(#sk${n})"/><g filter="url(#bl${n})"><ellipse cx="420" cy="260" rx="380" ry="170" fill="#ff4fa3" opacity=".32"/><ellipse cx="1280" cy="640" rx="420" ry="200" fill="#3a6bff" opacity=".35"/><ellipse cx="840" cy="120" rx="320" ry="110" fill="#22d3c5" opacity=".22"/></g>${stars(r,300,900)}
<g><circle cx="980" cy="470" r="230" fill="url(#pl${n})"/><circle cx="980" cy="470" r="230" fill="url(#sh${n})"/><g transform="rotate(-16 980 470)"><ellipse cx="980" cy="470" rx="400" ry="72" fill="none" stroke="url(#rg${n})" stroke-width="22" opacity=".9"/><ellipse cx="980" cy="470" rx="448" ry="82" fill="none" stroke="#ffd9a8" stroke-width="3" opacity=".4"/></g><path d="M740 470 a240 240 0 0 0 480 0" fill="none"/></g>
<circle cx="560" cy="330" r="34" fill="url(#pl${n})"/><circle cx="560" cy="330" r="34" fill="url(#sh${n})"/>`},
ash(n,r){let e="";for(let i=0;i<90;i++)e+=`<circle cx="${(r()*1600).toFixed(0)}" cy="${(r()*850).toFixed(0)}" r="${(1+r()*2.6).toFixed(1)}" fill="#ff8a3d" opacity="${(.2+r()*.7).toFixed(2)}"/>`;
return `<rect width="1600" height="900" fill="url(#sk${n})"/><circle cx="800" cy="330" r="300" fill="#ff5a1f" opacity=".5" filter="url(#bl${n})"/>${e}
<path d="M300 900 L700 330 L760 300 L840 300 L900 330 L1300 900Z" fill="#12060a"/><path d="M700 330 L760 300 L840 300 L900 330 L820 346 L780 346Z" fill="#ff7a2b"/><g filter="url(#bl${n})"><path d="M790 340 C770 480 830 560 760 760" stroke="#ff6a1f" stroke-width="16" fill="none"/><path d="M830 345 C860 470 810 580 900 800" stroke="#ff9a3d" stroke-width="12" fill="none"/></g><path d="M790 340 C770 480 830 560 760 760" stroke="#ffd08a" stroke-width="3" fill="none"/><path d="M830 345 C860 470 810 580 900 800" stroke="#ffd08a" stroke-width="2" fill="none"/>
${ridge(r,790,90,50,"#080204")}`}
};
const DEF={
aurora:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#030816"/><stop offset=".55" stop-color="#0b2a40"/><stop offset="1" stop-color="#1a5a62"/></linearGradient><linearGradient id="au{n}"><stop offset="0" stop-color="#37ffb0"/><stop offset=".5" stop-color="#3ad0ff"/><stop offset="1" stop-color="#9a6bff"/></linearGradient><linearGradient id="av{n}"><stop offset="0" stop-color="#9a6bff"/><stop offset="1" stop-color="#37ffb0"/></linearGradient><linearGradient id="fg{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#9fe7ff" stop-opacity="0"/><stop offset="1" stop-color="#9fe7ff" stop-opacity=".35"/></linearGradient>',
harbor:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#150b38"/><stop offset=".4" stop-color="#6d2a74"/><stop offset=".68" stop-color="#ff8a4c"/><stop offset="1" stop-color="#ffd08a"/></linearGradient><linearGradient id="sea{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffa45f"/><stop offset=".18" stop-color="#6a2f66"/><stop offset="1" stop-color="#0d0720"/></linearGradient>',
dunes:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1f0b2e"/><stop offset=".45" stop-color="#b9380f"/><stop offset=".72" stop-color="#fdba74"/><stop offset="1" stop-color="#fde7b0"/></linearGradient>',
city:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#07021a"/><stop offset=".5" stop-color="#3b0a5e"/><stop offset="1" stop-color="#ff2e88"/></linearGradient><linearGradient id="wet{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#3a0a52"/><stop offset="1" stop-color="#07021a"/></linearGradient>',
forest:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#0c2424"/><stop offset=".6" stop-color="#2f6b5a"/><stop offset="1" stop-color="#a6d9a0"/></linearGradient><linearGradient id="fg{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#cdf5df" stop-opacity="0"/><stop offset="1" stop-color="#cdf5df" stop-opacity=".45"/></linearGradient>',
tide:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#01040f"/><stop offset=".6" stop-color="#0b2a6b"/><stop offset="1" stop-color="#2a6bc4"/></linearGradient>',
space:'<radialGradient id="sk{n}" cx=".6" cy=".5" r=".9"><stop offset="0" stop-color="#1b0e3d"/><stop offset="1" stop-color="#02010a"/></radialGradient><radialGradient id="pl{n}" cx=".35" cy=".3" r=".9"><stop offset="0" stop-color="#ffd7a0"/><stop offset=".55" stop-color="#d9622b"/><stop offset="1" stop-color="#5a1620"/></radialGradient><radialGradient id="sh{n}" cx=".3" cy=".25" r=".85"><stop offset=".45" stop-color="#000" stop-opacity="0"/><stop offset="1" stop-color="#05010f" stop-opacity=".92"/></radialGradient><linearGradient id="rg{n}"><stop offset="0" stop-color="#ffcf8a" stop-opacity="0"/><stop offset=".5" stop-color="#ffe2b8"/><stop offset="1" stop-color="#ffcf8a" stop-opacity="0"/></linearGradient>',
ash:'<linearGradient id="sk{n}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#0d0304"/><stop offset=".55" stop-color="#6e170b"/><stop offset="1" stop-color="#ff6a2b"/></linearGradient>'};
/* Generated cover artwork, shared by every card that has no picture of its own.
   Eight scenes are defined once as <symbol>s; cards just <use> them (tiny markup, no network). */
const SCENES = ['aurora', 'harbor', 'dunes', 'city', 'forest', 'tide', 'space', 'ash'];
(function () {
  let out = '';
  SCENES.forEach((k, n) => {
    out += `<symbol id="sc${n}" viewBox="0 0 1600 900" preserveAspectRatio="xMidYMid slice"><defs>${DEF[k].replace(/\{n\}/g, n)}<filter id="bl${n}" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation="28"/></filter></defs>${SC[k](n, R(n * 13 + 5))}</symbol>`;
  });
  const s = document.createElement('div');
  s.style.cssText = 'position:absolute;width:0;height:0;overflow:hidden';
  s.setAttribute('aria-hidden', 'true');
  s.innerHTML = `<svg width="0" height="0" xmlns="http://www.w3.org/2000/svg"><defs>${out}</defs></svg>`;
  document.body.prepend(s);
})();
const artHash = t => { let h = 7; for (const c of String(t || '')) h = (h * 33 + c.charCodeAt(0)) >>> 0; return h; };
/* picture for a title: one of the eight scenes, tinted differently per title */
window.artFor = function (title) {
  const h = artHash(title), n = h % 8, rot = (h >> 3) % 70 - 35;
  return `<svg class="gart" aria-hidden="true" style="filter:hue-rotate(${rot}deg)"><use href="#sc${n}" width="100%" height="100%"/></svg>`;
};
})();
