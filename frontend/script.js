const $ = id => document.getElementById(id);
const unitSets = {
 length:["м","км","мили","футы","дюймы"], weight:["кг","г","фунты"],
 temperature:["°C","°F","K"], area:["м²","км²","га","акры"],
 volume:["л","мл","м³"], time:["сек","мин","ч","дни"]
};
const categoryNames={length:"Длина",weight:"Вес",temperature:"Температура",area:"Площадь",volume:"Объём",time:"Время"};
let currentCategory="length";
const fmt=n=>Number(n).toLocaleString("ru-RU",{maximumFractionDigits:8});
function showError(message){$("error-message").textContent=message;$("error-message").classList.remove("hidden")}
function clearError(){$("error-message").classList.add("hidden")}
function setOptions(select,values){select.innerHTML=values.map(v=>`<option value="${v}">${v}</option>`).join("")}
function updateConversion(){
 const value=Number($("convert-value").value),from=$("from-unit").value,to=$("to-unit").value;
 if($("convert-value").value===""){ $("convert-result").textContent="—"; $("result-line").textContent="Введите значение";return}
 let result;
 if(currentCategory==="temperature"){
  let c=from==="°C"?value:from==="°F"?(value-32)*5/9:value-273.15;
  result=to==="°C"?c:to==="°F"?c*9/5+32:c+273.15;
 } else {
  const factors={length:{"м":1,"км":1000,"мили":1609.344,"футы":.3048,"дюймы":.0254},weight:{"кг":1,"г":.001,"фунты":.45359237},area:{"м²":1,"км²":1e6,"га":1e4,"акры":4046.8564224},volume:{"л":1,"мл":.001,"м³":1000},time:{"сек":1,"мин":60,"ч":3600,"дни":86400}};
  result=value*factors[currentCategory][from]/factors[currentCategory][to];
 }
 $("convert-result").textContent=fmt(result);
 $("result-line").textContent=`${fmt(value)} ${from} = ${fmt(result)} ${to}`;
}
function chooseCategory(cat){
 currentCategory=cat;
 document.querySelectorAll(".category").forEach(b=>b.classList.toggle("active",b.dataset.category===cat));
 setOptions($("from-unit"),unitSets[cat]);setOptions($("to-unit"),unitSets[cat]);
 $("from-unit").selectedIndex=0;$("to-unit").selectedIndex=1;
 updateConversion();
}
function switchTab(tab){
 document.querySelectorAll(".tab,.nav-item").forEach(b=>b.classList.toggle("active",b.dataset.tab===tab));
 document.querySelectorAll(".panel").forEach(p=>p.classList.toggle("active",p.id===`panel-${tab}`));
 const titles={convert:"Конвертер единиц",nutrition:"Калькулятор БЖУК",math:"Математический помощник",physics:"Физические формулы"};
 $("section-title").textContent=titles[tab];clearError();
}
document.querySelectorAll("[data-tab]").forEach(b=>b.addEventListener("click",()=>switchTab(b.dataset.tab)));
document.querySelectorAll(".category").forEach(b=>b.addEventListener("click",()=>chooseCategory(b.dataset.category)));
$("convert-value").addEventListener("input",updateConversion);
$("from-unit").addEventListener("change",updateConversion);$("to-unit").addEventListener("change",updateConversion);
$("swap").addEventListener("click",()=>{const a=$("from-unit").value,b=$("to-unit").value;$("from-unit").value=b;$("to-unit").value=a;updateConversion()});
chooseCategory("length");

$("nutrition-calc").addEventListener("click",()=>{
 clearError();const p=Number($("protein").value),f=Number($("fat").value),c=Number($("carbs").value);
 if([p,f,c].some(v=>v<0)||[$("protein").value,$("fat").value,$("carbs").value].some(v=>v===""))return showError("Введи неотрицательные значения белков, жиров и углеводов.");
 const pk=p*4,fk=f*9,ck=c*4,total=pk+fk+ck;
 $("nutrition-answer").innerHTML=`<span class="answer-label">ЭНЕРГЕТИЧЕСКАЯ ЦЕННОСТЬ</span><strong>${fmt(total)} <small>ккал</small></strong><p>Белки: ${fmt(pk)} · Жиры: ${fmt(fk)} · Углеводы: ${fmt(ck)} ккал</p>`;
});
const mathType=$("math-type");
function renderMathFields(){
 const type=mathType.value;
 const fields={
  expression:'<label class="input-wrap">Выражение<input id="math-expression" value="(12 + 8) / 4" placeholder="Например: (12 + 8) / 4"></label>',
  linear:'<label class="input-wrap">Коэффициент a<input id="math-a" type="number" value="2" inputmode="decimal"></label><label class="input-wrap">Коэффициент b<input id="math-b" type="number" value="-8" inputmode="decimal"></label>',
  quadratic:'<label class="input-wrap">Коэффициент a<input id="math-a" type="number" value="1" inputmode="decimal"></label><label class="input-wrap">Коэффициент b<input id="math-b" type="number" value="-5" inputmode="decimal"></label><label class="input-wrap">Коэффициент c<input id="math-c" type="number" value="6" inputmode="decimal"></label>',
  percent:'<label class="input-wrap">Число<input id="math-a" type="number" value="250" inputmode="decimal"></label><label class="input-wrap">Процент, %<input id="math-b" type="number" value="15" inputmode="decimal"></label>',
  sqrt:'<label class="input-wrap">Число<input id="math-a" type="number" value="144" min="0" inputmode="decimal"></label>'
 };
 $("math-fields").innerHTML=fields[type];
}
mathType.addEventListener("change",renderMathFields);renderMathFields();
$("math-calc").addEventListener("click",async()=>{
 clearError();const type=mathType.value,payload={type};
 if(type==="expression")payload.expression=$("math-expression").value;
 else {payload.a=Number($("math-a").value);payload.b=$("math-b")?Number($("math-b").value):0;payload.c=$("math-c")?Number($("math-c").value):0}
 try{const data=await api("/api/math",payload);showAnswer("math-answer",data)}catch(e){showError(e.message)}
});
const physicsLabels={
 speed:["Путь, м","Время, с"],distance:["Скорость, м/с","Время, с"],force:["Масса, кг","Ускорение, м/с²"],density:["Масса, кг","Объём, м³"],work:["Сила, Н","Путь, м"],power:["Работа, Дж","Время, с"],pressure:["Сила, Н","Площадь, м²"],kinetic:["Масса, кг","Скорость, м/с"]
};
function updatePhysicsLabels(){const labels=physicsLabels[$("physics-type").value];$("physics-label-a").firstChild.textContent=labels[0];$("physics-label-b").firstChild.textContent=labels[1];$("physics-label-c").classList.toggle("hidden",!["speed"].includes($("physics-type").value));}
$("physics-type").addEventListener("change",updatePhysicsLabels);updatePhysicsLabels();
$("physics-calc").addEventListener("click",async()=>{
 clearError();const payload={formula:$("physics-type").value,a:Number($("physics-a").value),b:Number($("physics-b").value),c:Number($("physics-c").value)};
 try{const data=await api("/api/physics",payload);showAnswer("physics-answer",data)}catch(e){showError(e.message)}
});
async function api(url,payload){
 const response=await fetch(url,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)});
 const data=await response.json();if(!response.ok)throw new Error(data.error||"Не удалось выполнить расчёт");return data;
}
function showAnswer(id,data){
 const el=$(id);el.classList.remove("hidden");el.innerHTML=`<span class="answer-label">${data.title.toUpperCase()}</span><strong>${data.result}</strong><p><b>${data.equation}</b></p><p class="explanation">${data.explanation}</p>`;
}
