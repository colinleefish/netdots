// Visual prototype. Edits are session-only and never schedule network checks.
import {createInspector} from './inspector.js'

const $ = selector => document.querySelector(selector)
const call = (name,...args) => window.wails.Call.ByName('main.Controller.'+name,...args)
const slots = [
  ['Gateway','192.168.1.1:443','g','2 ms'],null,
  ['GitHub','https://github.com','g','54 ms'],null,
  ['Tokyo edge','edge.example.com:443','y','342 ms'],null,
  ['Home NAS','nas.local:443','r','Offline'],null,
  ['Mail relay','smtp.example.com:587','g','29 ms']
].map(item=>{
  if(!item)return null
  const [name,target,state,value]=item
  return {name,target,state,value,enabled:true,kind:target.startsWith('https:')?'HTTPS':'TCP',
          intervalMs:10000,timeoutMs:4000,slowAboveMs:250}
})
let paused=false, square=false
const inspector=createInspector(call,(index,row)=>{
  slots[index]=row
  render()
})
function openSlot(i){
  inspector.open(i,slots[i])
  render()
}
function closeSlot(){
  inspector.close()
  render()
}
function render(){
  const states=slots.map(row=>!row?.enabled?'.':paused?'u':row.state).join('')
  document.body.classList.toggle('square',square)
  $('#circle').setAttribute('aria-pressed',!square)
  $('#square').setAttribute('aria-pressed',square)
  $('#pause').textContent=paused?'Resume checks':'Pause checks'
  slots.forEach((row,i)=>{
    const button=$('#grid').children[i].firstElementChild
    button.setAttribute('aria-pressed',inspector.index===i)
    button.className=row?'':'empty'
    button.replaceChildren()
    if(!row){
      button.textContent='+'
      button.setAttribute('aria-label','Add monitor in slot '+(i+1))
      return
    }
    const indicator=document.createElement('i')
    indicator.className='light '+states[i]
    const label=document.createElement('span')
    label.textContent=row.name
    const value=!row.enabled?'Disabled':paused?'Paused':row.value
    button.dataset.tip=value
    button.setAttribute('aria-label',row.name+', '+value)
    button.append(indicator,label)
  })
  call('Preview',states,square).catch(console.error)
}
for(let i=0;i<9;i++){
  $('.logo').append(document.createElement('i'))
  const cell=document.createElement('div')
  cell.className='cell'
  const button=document.createElement('button')
  button.onclick=()=>inspector.index===i?closeSlot():openSlot(i)
  cell.append(button)
  $('#grid').append(cell)
  for(const sample of document.querySelectorAll('.sample')){
    const dot=document.createElement('i')
    dot.className='light '+(slots[i]?.state||'')
    if(!slots[i])dot.style.visibility='hidden'
    sample.append(dot)
  }
}
function navigate(settings){
  closeSlot()
  $('main').hidden=settings
  $('section').hidden=!settings
  $('nav [aria-current]').removeAttribute('aria-current')
  $(settings?'#settings':'#dashboard').setAttribute('aria-current','page')
}
$('#dashboard').onclick=()=>navigate(false)
$('#settings').onclick=()=>navigate(true)
$('#close').onclick=$('#cancel').onclick=closeSlot
$('#pause').onclick=()=>{paused=!paused;render()}
$('#circle').onclick=()=>{square=false;render()}
$('#square').onclick=()=>{square=true;render()}
$('main').onclick=e=>{if(!e.target.closest('.cell'))closeSlot()}
document.addEventListener('keydown',e=>{if(e.key==='Escape')closeSlot()})
render()
