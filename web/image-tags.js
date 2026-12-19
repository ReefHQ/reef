'use strict';
(()=>{
 const find=id=>document.getElementById(id),dialog=find('image-tags-dialog');let epoch=0,selection=null,page=1,more=false,total=0,tags=[],busy=false,preparing=false,query='',controller=null,cursors=[''];
 const supported=()=>!window.reefHost||window.reefHost==='local'||window.reefCapabilities?.includes('image-tags-v1');
 const parts=image=>{const i=image.lastIndexOf(':');return i>image.lastIndexOf('/')?[image.slice(0,i),image.slice(i+1)]:[image,'latest']};
 const extended=image=>{const base=parts(image)[0],head=base.split('/')[0];return image.lastIndexOf(':')<=image.lastIndexOf('/')||base.includes('/')&&(head.includes('.')||head.includes(':')||head==='localhost')&&!['docker.io','index.docker.io'].includes(head)};
 function valid(){const c=window.ReefImageTagContext?.();return selection&&supported()&&(!selection.extended||!window.reefHost||window.reefHost==='local'||window.reefCapabilities?.includes('image-tag-registries-v1'))&&(window.reefHost||'local')===selection.host&&c?.id===selection.id&&c.revision===selection.revision;}
 function controls(){const context=window.ReefImageTagContext?.(),tag=find('image-tags-list').value;find('image-tags-search-button').disabled=busy||preparing;find('image-tags-list').disabled=busy||preparing;find('image-tags-previous').disabled=busy||preparing||page<=1;find('image-tags-next').disabled=busy||preparing||!more;find('image-tags-prepare').disabled=busy||preparing||window.reefAccess?.canWrite===false||!valid()||context?.dirty||context?.busy||!tags.includes(tag)||tag===(selection?parts(selection.image)[1]:'');find('image-tags-help').textContent=context?.busy?'Wait for project operations and image checks to finish.':context?.dirty?'Save or discard existing editor changes before preparing a tag change.':'Preparing a draft does not save, download or deploy an image.';}
 function close(){epoch++;controller?.abort();controller=null;selection=null;busy=false;preparing=false;if(dialog.open)dialog.close();}
 async function load(nextPage=1){if(!valid()){close();return}const ticket=++epoch,chosen={...selection};controller?.abort();controller=new AbortController();busy=true;tags=[];more=false;controls();find('image-tags-list').replaceChildren();find('image-tags-error').hidden=true;find('image-tags-status').textContent='Loading tags…';
  try{const params=new URLSearchParams({id:chosen.id,service:chosen.service,revision:chosen.revision,search:query,page:String(nextPage),cursor:cursors[nextPage-1]||'',extended:chosen.extended?'yes':'no'});const data=await(await request('/api/image-tags?'+params,{signal:controller.signal},chosen.host)).json();if(ticket!==epoch||!dialog.open)return;if(!valid()){close();return}if(data.revision!==chosen.revision||data.image!==chosen.image)throw Error('The saved service image changed. Check image updates and reopen the tag browser.');tags=data.tags;page=data.page;more=data.more;total=data.total;cursors[nextPage]=data.next_cursor||'';find('image-tags-list').replaceChildren(...tags.map(tag=>new Option(tag+(tag===parts(chosen.image)[1]?' · current':''),tag)));find('image-tags-list').value='';find('image-tags-status').textContent=tags.length?`${total>=0?total+' matching tags · ':''}page ${page} · ${tags.length} shown`:more?'No matches in this search segment. Use Next to continue.':'No tags match this search.';
  }catch(e){if(ticket===epoch&&e.name!=='AbortError'){find('image-tags-error').textContent=e.message;find('image-tags-error').hidden=false;find('image-tags-status').textContent=({authentication_required:'Registry sign-in required on this host.',rate_limited:'Registry request limit reached. Try again later.',unsupported_registry:'Tag listing is unavailable for this repository.',registry_not_authorized:'Registry access needs configuration on this host.',registry_unavailable:'Registry unavailable. Try Search again.'})[e.code]||'Tag list unavailable. Try Search again.';}}
  finally{if(ticket===epoch){busy=false;controls();}}
 }
 find('image-tags-search-form').addEventListener('submit',event=>{event.preventDefault();if(busy||preparing)return;query=find('image-tags-search').value.trim();cursors=[''];load(1);});find('image-tags-next').addEventListener('click',()=>{if(!busy&&!preparing&&more)load(page+1)});find('image-tags-previous').addEventListener('click',()=>{if(!busy&&!preparing&&page>1)load(page-1)});find('image-tags-list').addEventListener('change',controls);
 find('image-tags-prepare').addEventListener('click',async()=>{
  controls();
  if(find('image-tags-prepare').disabled)return;
  const ticket=epoch,chosen={...selection,token:epoch},tag=find('image-tags-list').value;
  const candidate=parts(chosen.image)[0]+':'+tag;
  const status=find('image-tags-status'),errorNotice=find('image-tags-error');
  const listStatus=status.textContent;
  preparing=true;
  errorNotice.hidden=true;
  status.textContent='Preparing and validating tag change…';
  controls();
  try{
   await window.ReefPrepareImageVersion(chosen.service,{...chosen,candidate});
  }catch(error){
   if(ticket===epoch&&dialog.open){
    errorNotice.textContent=error.message;
    errorNotice.hidden=false;
   }
  }finally{
   if(ticket===epoch&&dialog.open){
    preparing=false;
    status.textContent=listStatus;
    controls();
   }
  }
 });
 find('image-tags-close').addEventListener('click',close);dialog.addEventListener('close',()=>{epoch++;controller?.abort();selection=null;});window.addEventListener('reef-host-changed',close);window.addEventListener('reef-open-project',close);window.addEventListener('reef-state',()=>{if(dialog.open){if(!valid())close();else controls();}});
 window.ReefImageTags={close,isCurrent(choice){return dialog.open&&valid()&&choice.token===epoch&&selection.service===choice.service&&selection.image===choice.image;},open(project,service){close();const c=window.ReefImageTagContext?.();if(!supported()||!c||c.id!==project.id||extended(service.image)&&window.reefHost&&window.reefHost!=='local'&&!window.reefCapabilities?.includes('image-tag-registries-v1'))return;selection={id:project.id,service:service.service,host:window.reefHost||'local',image:service.image,revision:c.revision,extended:extended(service.image)};cursors=[''];page=1;query='';tags=[];find('image-tags-search').value='';find('image-tags-source').textContent=`${window.reefHostName||'Local'} · ${project.name||project.id} · ${service.service} · ${service.image}${service.image.lastIndexOf(':')<=service.image.lastIndexOf('/')?' · latest (implicit)':''}`;dialog.showModal();load();}};
})();
