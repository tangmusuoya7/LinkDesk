window.appearance=(t,save=false)=>{
 document.documentElement.dataset.theme=t
 if(save){try{localStorage.ldTheme=t}catch{}
 if(window.LDnative)location.href='linkdesk://'+t;else window.persist?.(t)}
 window.dispatchEvent(new Event('appearance'))
}
let initial=matchMedia('(prefers-color-scheme:dark)').matches?'dark':'light'
try{if(['light','dark'].includes(localStorage.ldTheme))initial=localStorage.ldTheme}catch{}
appearance(initial)
