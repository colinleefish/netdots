const timing=[
  ['Check interval','intervalMs',[1000,5000,10000,30000,60000]],
  ['Timeout','timeoutMs',[1000,2000,4000,5000,10000]],
  ['Slow above','slowAboveMs',[100,250,500,1000]]
]

export function createInspector(call,save){
  const form=document.querySelector('form')
  const fields=form.elements
  const detail=document.querySelector('#detail')
  for(const [name,key,choices] of timing){
    const label=document.createElement('label')
    label.textContent=name
    const select=document.createElement('select')
    select.name=key
    for(const ms of choices){
      const text=ms<1000?ms+' ms':ms===1000?'1 second':ms/1000+' seconds'
      select.add(new Option(text,ms))
    }
    label.append(select)
    document.querySelector('#timing').append(label)
  }
  let index=null, original
  function hint(){
    fields.target.placeholder=fields.kind.value==='TCP'?'host:port':'https://example.com'
  }
  form.onchange=hint
  function open(i,row){
    const expanding=index===null
    index=i
    original=row
    document.querySelector('#title').textContent=row?.name||'New monitor'
    detail.textContent='Slot '+(i+1)+(row?'   ·   '+(row.enabled?row.value:'Disabled'):'   ·   Preview')
    fields.enabled.checked=row?.enabled??true
    fields.label.value=row?.name||''
    fields.kind.value=row?.kind||'TCP'
    fields.target.value=row?.target||''
    for(const [,key,choices] of timing)fields[key].value=row?.[key]??(key==="slowAboveMs"?250:choices[2])
    hint()
    form.hidden=false
    if(expanding)call('Inspector',true).catch(console.error)
  }
  function close(){
    if(index===null)return
    index=null
    form.hidden=true
    call('Inspector',false).catch(console.error)
  }
  form.onsubmit=e=>{
    e.preventDefault()
    const unchanged=original?.target===fields.target.value && original.kind===fields.kind.value
    const row={enabled:fields.enabled.checked,name:fields.label.value.trim(),kind:fields.kind.value,
      target:fields.target.value.trim(),state:unchanged?original.state:'u',value:unchanged?original.value:'Preview'}
    for(const [,key] of timing)row[key]=Number(fields[key].value)
    const i=index
    close()
    save(i,row)
  }
  document.querySelector('#test').onclick=()=>{detail.textContent='Preview only · No network request sent'}
  return {open,close,get index(){return index}}
}
