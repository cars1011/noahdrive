(function(){
  if(window.parent===window||window.top!==window.parent)return;
  function melde(){parent.postMessage({noah:"seite",titel:document.title,pfad:location.pathname+location.search+location.hash},"*")}
  addEventListener("DOMContentLoaded",melde);addEventListener("hashchange",melde);addEventListener("pageshow",melde);
  addEventListener("click",function(e){
    var a=e.target&&e.target.closest&&e.target.closest("a[href]");
    if(!a||e.defaultPrevented||!/^https?:$/.test(a.protocol||"")||a.host===location.host)return;
    e.preventDefault();parent.postMessage({noah:"extern",url:a.href},"*");
  });
  addEventListener("keydown",function(e){
    if(e.key==="/"&&!/^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)&&!e.target.isContentEditable){e.preventDefault();parent.postMessage({noah:"suche"},"*")}
  });
})();
