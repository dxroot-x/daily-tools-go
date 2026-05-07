function openSidebar(){document.getElementById("sidebar").classList.add("open");document.getElementById("overlay").classList.add("open")}
function closeSidebar(){document.getElementById("sidebar").classList.remove("open");document.getElementById("overlay").classList.remove("open")}
document.addEventListener("DOMContentLoaded",()=>{
  const path=window.location.pathname;
  document.querySelectorAll(".nav-item").forEach(a=>{if(a.getAttribute("href")===path)a.classList.add("active")});
  const inp=document.getElementById("tool-search");
  if(inp){
    document.addEventListener("keydown",e=>{
      if(e.key==="/"&&document.activeElement.tagName!=="INPUT"&&document.activeElement.tagName!=="TEXTAREA"){e.preventDefault();inp.focus()}
      if(e.key==="Escape"&&document.activeElement===inp){inp.value="";inp.blur();filterTools("")}
      if(e.key==="Escape"){const sb=document.getElementById("sidebar");if(sb.classList.contains("open"))closeSidebar()}
    });
    inp.addEventListener("input",e=>filterTools(e.target.value.toLowerCase().trim()));
  }
  initUploadZone();
});
function filterTools(q){
  document.querySelectorAll(".nav-item").forEach(item=>{
    const name=item.textContent.toLowerCase();
    item.style.display=!q||name.includes(q)?"":"none";
  });
}
function showToast(msg,type="info",dur=3000){
  const c=document.getElementById("toast-container");if(!c)return;
  const icons={success:"bi-check-circle-fill",error:"bi-exclamation-circle-fill",info:"bi-info-circle-fill",warning:"bi-exclamation-triangle-fill"};
  const t=document.createElement("div");t.className="toast toast-"+type;
  t.innerHTML='<i class="bi '+icons[type]+'"></i><span>'+msg+'</span><button class="toast-close" onclick="this.parentElement.remove()">&times;</button>';
  c.appendChild(t);setTimeout(()=>t.remove(),dur);
}
function initUploadZone(){
  document.querySelectorAll(".upload-zone").forEach(zone=>{
    const input=zone.querySelector("input[type='file']");if(!input)return;
    zone.addEventListener("dragover",e=>{e.preventDefault();zone.classList.add("dragover")});
    zone.addEventListener("dragleave",()=>zone.classList.remove("dragover"));
    zone.addEventListener("drop",e=>{e.preventDefault();zone.classList.remove("dragover");input.files=e.dataTransfer.files;input.dispatchEvent(new Event("change"))});
    input.addEventListener("change",()=>{
      const f=input.files[0];if(!f)return;
      zone.querySelector(".upload-prompt").innerHTML='<i class="bi bi-file-earmark"></i><p>'+f.name+'</p><span>'+formatSize(f.size)+'</span>';
    });
  });
}
function formatSize(b){if(b<1024)return b+" B";if(b<1048576)return(b/1024).toFixed(1)+" KB";return(b/1048576).toFixed(1)+" MB"}
