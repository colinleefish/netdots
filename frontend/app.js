const demo = [
 [
  "Gateway",
  "TCP",
  "2 ms"
 ],
 [
  "Cloudflare",
  "HTTPS",
  "18 ms"
 ],
 [
  "GitHub",
  "HTTPS",
  "54 ms"
 ],
 [
  "Office VPN",
  "TCP",
  "36 ms"
 ],
 [
  "Tokyo edge",
  "TCP",
  "342 ms"
 ],
 [
  "Status page",
  "HTTPS",
  "83 ms"
 ],
 [
  "Home NAS",
  "TCP",
  "Offline"
 ],
 [
  "Registry",
  "HTTPS",
  "45 ms"
 ],
 [
  "Mail relay",
  "TCP",
  "29 ms"
 ]
]
const $ = selector => document.querySelector(selector)
const call = (method, ...args) => window.wails.Call.ByName('main.Controller.' + method, ...args)
const saved = JSON.parse(localStorage.getItem('monitors') || '{}')
const rows = demo.map(([name,kind,value],i) =>
  saved[i] ? {...saved[i], state:'u', value:'…'} :
  {name,kind,value,state:i===4?'y':i===6?'r':'g'})
let editing, paused = false
let previous = ''
function render(){
  const states = rows.map(row => paused?'u':row.state).join('')
  const count = s => states.split(s).length-1
  const live = Object.keys(saved).length
  $('#mode').textContent = live ? live+' LIVE / '+(9-live)+' DEMO' : 'DEMO'
  $('#summary').textContent = paused ? 'Checks paused' :
    count('g')+' healthy   ·   '+count('y')+' slow   ·   '+count('r')+' offline'
  $('#grid').innerHTML = [...states].map(s=>'<i class="'+s+'"></i>').join('')
  rows.forEach(({name,kind,target,value},i)=>{
    const button = $('section').children[i]
    button.querySelector('i').className = states[i]
    button.querySelector('b').textContent = name
    button.querySelector('span').textContent = (!target && live?'D · ':'')+kind
    button.querySelector('strong').textContent = paused?'—':value
  })
  if(previous!==states+live){
    previous=states+live
    call('Update',states,9-live).catch(()=>{previous='';$('#mode').textContent='TRAY ERROR'})
  }
}
async function check(row){
  if(!row.target || paused || row.busy)return
  row.busy=true
  try{
    const ms=await call('Check',row.kind,row.target)
    row.state=ms>250?'y':'g'
    row.value=ms+' ms'
  }catch{
    row.state='r'
    row.value='Offline'
  }finally{
    row.busy=false
    render()
  }
}
function edit(i){
  editing=i
  const row=rows[i]
  $('#slot').textContent='0'+(i+1)
  $('#label').value=row.name
  $('#kind').value=row.kind
  $('#target').value=row.target||''
  $('#kind').onchange()
  $('#hint').textContent=row.target?'Saved locally on this device.':'Saving replaces this demo with a live check.'
  $('main').hidden=true
  $('form').hidden=false
}
$('#kind').onchange=()=>{
  const tcp=$('#kind').value==='TCP'
  $('#target').placeholder=tcp?'edge.example.com:443':'https://example.com'
  $('#target').pattern=tcp?'.+:[0-9]{1,5}':'https://.+'
}
function back(){
  $('form').hidden=true
  $('main').hidden=false
}
$('#back').onclick=back
$('form').onsubmit=e=>{
  e.preventDefault()
  saved[editing]={name:$('#label').value.trim(),kind:$('#kind').value,target:$('#target').value.trim()}
  localStorage.setItem('monitors',JSON.stringify(saved))
  rows[editing]={...saved[editing],state:'u',value:'…'}
  back()
  render()
  check(rows[editing])
}
$('#pause').onclick=()=>{
  paused=!paused
  $('#pause').textContent=paused?'Resume checks':'Pause checks'
  render()
  if(!paused)rows.forEach(check)
}
$('#quit').onclick=()=>call('Quit')
rows.forEach((_,i)=>{
  const button=document.createElement('button')
  button.innerHTML='<i></i><b></b><span></span><strong></strong>'
  button.onclick=()=>edit(i)
  $('section').append(button)
})
render()
rows.forEach(check)
setInterval(()=>rows.forEach(check),10000)
