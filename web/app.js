"use strict";

const $ = id => document.getElementById(id);
const checks = [
  ["brakes_ok", "Тормозная система"],
  ["steering_ok", "Рулевое управление"],
  ["lights_ok", "Осветительные приборы"],
  ["tires_ok", "Шины и колёса"],
  ["wipers_ok", "Стеклоочистители"]
];
const pages = {
  inspections: ["Техосмотры", "Регистрация и проверка технического состояния автомобилей.", "Журнал техосмотров", "+ Новый техосмотр"],
  vehicles: ["Автомобили", "Регистрация транспортных средств и просмотр карточек.", "Реестр автомобилей", "+ Добавить автомобиль"],
  conclusions: ["Заключения", "Результаты, сформированные сервисом заключений.", "Журнал заключений", ""]
};
const errors = {
  "invalid vehicle data": "Проверьте VIN, госномер, марку и модель.",
  "vehicle with this VIN already exists": "Автомобиль с таким VIN уже зарегистрирован.",
  "vehicle not found": "Автомобиль не найден.",
  "invalid vehicle id": "Некорректный ID автомобиля.",
  "inspection not found": "Техосмотр не найден.",
  "invalid inspection id": "Некорректный ID техосмотра.",
  "all checks must be completed": "Заполните все пять проверок.",
  "inspection is already completed": "Техосмотр уже завершён.",
  "inspection cannot be updated": "Не удалось изменить техосмотр. Обновите данные.",
  "inspection is not completed": "Сначала завершите техосмотр.",
  "inspection checks are incomplete": "Результаты проверок заполнены не полностью.",
  "conclusion not found": "Заключение ещё не сформировано.",
  "inspection service unavailable": "Сервис техосмотров недоступен.",
  "inspection service timeout": "Сервис техосмотров не ответил вовремя.",
  "internal server error": "Внутренняя ошибка сервиса."
};
let tab = "inspections";
let data = {vehicles: [], inspections: [], conclusions: []};
let loaded = {vehicles: false, inspections: false, conclusions: false};
let refreshInFlight = null;
let healthInFlight = null;
let modalState = null;
let busy = false;
let noticeTimer = null;

const esc = value => String(value ?? "").replace(/[&<>"']/g, c => ({
  "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
})[c]);
const sameID = (a, b) => String(a) === String(b);
const byID = (items, id) => items.find(i => sameID(i.id, id));
const vehicleFor = item => byID(data.vehicles, item.vehicle_id);
const conclusionFor = id => data.conclusions.find(c => sameID(c.inspection_id, id));
const inspectionComplete = item => item.status === "completed";
const filled = item => checks.filter(([key]) => typeof item[key] === "boolean").length;
const vehicleName = vehicle => vehicle ? [vehicle.brand, vehicle.model].join(" ") : "Автомобиль не найден";
const timeText = value => {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? String(value) : date.toLocaleString("ru-RU", {dateStyle:"short", timeStyle:"short"});
};
const badge = (text, type = "") => `<span class="pill ${type}">${esc(text)}</span>`;
const statusBadge = item => inspectionComplete(item) ? badge("Завершён","good") : badge("Черновик","draft");
const resultBadge = result => result ? (result.passed === true ? badge("Пройден","good") : badge("Не пройден","bad")) : loaded.conclusions ? badge("Ожидание","pending") : badge("Нет данных");
const rowButton = (action, id, label) => `<button type="button" class="text-button" data-action="${esc(action)}" data-id="${esc(id)}">${esc(label)}</button>`;

async function request(service, path, method = "GET", body) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 15000);
  try {
    const response = await fetch(`/api/${service}${path}`, {
      method, signal: controller.signal, cache: "no-store",
      ...(body === undefined ? {} : {headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)})
    });
    let payload;
    try { payload = await response.json(); } catch { payload = null; }
    if (!response.ok) {
      const message = payload?.message || payload?.error;
      throw new Error(errors[message] || (message ? `Ошибка сервиса: ${message}` : `Ошибка запроса (HTTP ${response.status}).`));
    }
    return payload;
  } catch (error) {
    if (error.name === "AbortError") throw new Error("Сервис не ответил вовремя. Обновите данные перед повтором.");
    if (error instanceof TypeError) throw new Error("Нет связи с сервером. Проверьте запуск контейнеров.");
    throw error;
  } finally { clearTimeout(timer); }
}
function listFrom(payload, key) {
  const items = Array.isArray(payload) ? payload : payload?.[key];
  if (items === null || payload === null) return [];
  if (!Array.isArray(items)) throw new Error("Получен неожиданный формат списка.");
  return items;
}
function notify(message, error = false) {
  clearTimeout(noticeTimer);
  const el = $("notice");
  el.textContent = message;
  el.className = "notice" + (error ? " error" : "");
  el.hidden = !message;
  if (!error && message) noticeTimer = setTimeout(() => { el.hidden = true; }, 7000);
}
function setHealth(service, ok) {
  $(service+"-dot").className = "dot " + (ok ? "online" : "offline");
  $(service+"-health").textContent = ok ? "Доступен" : "Недоступен";
}
async function refreshHealth() {
  if (healthInFlight) return healthInFlight;
  healthInFlight = (async () => {
    const results = await Promise.allSettled([
      request("inspection","/health"),
      request("conclusion","/health")
    ]);
    ["inspection","conclusion"].forEach((service, i) => {
      const result = results[i];
      setHealth(service, result.status === "fulfilled" && result.value?.status === "ok");
    });
  })();
  try { await healthInFlight; }
  finally { healthInFlight = null; }
}
async function refreshData(quiet = false) {
  if (refreshInFlight) return refreshInFlight;
  $("refresh").disabled = true;
  refreshInFlight = (async () => {
    const queries = [
      ["vehicles","inspection","/vehicles"],
      ["inspections","inspection","/inspections"],
      ["conclusions","conclusion","/conclusions"]
    ];
    const results = await Promise.allSettled([
      ...queries.map(async ([key, svc, path]) => listFrom(await request(svc,path),key)),
      refreshHealth()
    ]);
    const failures = [];
    queries.forEach(([key], i) => {
      if (results[i].status === "fulfilled") { data[key] = results[i].value; loaded[key] = true; }
      else { failures.push(results[i].reason.message); }
    });
    if (failures.length) notify("Не удалось обновить часть данных. " + [...new Set(failures)].join(" "), true);
    else {
      $("updated").textContent = "Обновлено: " + timeText(new Date());
      if (!quiet) notify("");
    }
    render();
  })();
  try { return await refreshInFlight; }
  finally { refreshInFlight = null; $("refresh").disabled = false; }
}
async function afterMutation() {
  if (refreshInFlight) await refreshInFlight;
  await refreshData(true);
}
function chooseTab(value) {
  tab = value;
  document.querySelectorAll(".nav-button").forEach(button => {
    const active = button.dataset.tab === tab;
    button.classList.toggle("active", active);
    if (active) button.setAttribute("aria-current","page");
    else button.removeAttribute("aria-current");
  });
  const [title, subtitle, table, action] = pages[tab];
  $("page-title").textContent = title;
  $("page-subtitle").textContent = subtitle;
  $("table-title").textContent = table;
  $("primary-action").textContent = action;
  $("primary-action").hidden = !action;
  $("search").value = "";
  $("status-filter").hidden = tab === "vehicles";
  const options = tab === "inspections" ? [["all","Все статусы"],["draft","Черновики"],["completed","Завершённые"],["pending","Ожидают заключения"]]
    : [["all","Все результаты"],["passed","Пройдено"],["failed","Не пройдено"]];
  $("status-filter").replaceChildren(...options.map(([value, name]) => new Option(name,value)));
  render();
}
function progress(item) {
  return `<div class="progress" aria-label="Заполнено ${filled(item)} из 5">${checks.map(([key,label]) =>
    `<span title="${esc(label)}" class="${item[key] === true ? "check-yes" : item[key] === false ? "check-no" : ""}"></span>`).join("")}</div><small>${filled(item)} из 5</small>`;
}
function carCell(vehicle, fallbackID) {
  return vehicle ? `<strong>${esc(vehicleName(vehicle))}</strong><small>${esc(vehicle.plate_number)} · #${esc(vehicle.id)}</small>`
    : `<strong>Автомобиль #${esc(fallbackID)}</strong><small>Данные недоступны</small>`;
}
function matches(item) {
  const query = $("search").value.trim().toLocaleLowerCase("ru");
  let parts = [item.id];
  if(tab === "vehicles") parts.push(item.vin,item.plate_number,item.brand,item.model);
  else {
    const inspection = tab === "inspections" ? item : byID(data.inspections,item.inspection_id);
    const vehicle = inspection && vehicleFor(inspection);
    parts.push(inspection?.id,inspection?.vehicle_id,vehicle?.vin,vehicle?.plate_number,vehicleName(vehicle),item.comment);
  }
  if (query && !parts.join(" ").toLocaleLowerCase("ru").includes(query)) return false;
  const filter = $("status-filter").value;
  if(tab === "inspections") {
    if(filter === "pending") return inspectionComplete(item) && !conclusionFor(item.id);
    if(filter !== "all" && filter !== "") return item.status === filter;
  }
  if(tab === "conclusions" && filter !== "all") return filter === "passed" ? item.passed === true : item.passed === false;
  return true;
}
function render() {
  $("metric-vehicles").textContent = loaded.vehicles ? data.vehicles.length : "—";
  $("metric-drafts").textContent = loaded.inspections ? data.inspections.filter(i=>i.status==="draft").length : "—";
  $("metric-passed").textContent = loaded.conclusions ? data.conclusions.filter(i=>i.passed===true).length : "—";
  $("metric-failed").textContent = loaded.conclusions ? data.conclusions.filter(i=>i.passed===false).length : "—";
  const items = data[tab].filter(matches).slice().reverse();
  const heads = tab === "vehicles" ? ["ID","Автомобиль","Госномер","VIN","Действия"]
    : tab === "inspections" ? ["ID","Автомобиль","Создан","Проверки","Статус","Заключение","Действия"]
    : ["ID","Техосмотр / автомобиль","Результат","Заключение","Дата","Действия"];
  $("table-head").innerHTML = "<tr>" + heads.map(h=>`<th scope="col">${h}</th>`).join("") + "</tr>";
  $("table-body").innerHTML = items.map(item => {
    if(tab==="vehicles") return `<tr><td>#${esc(item.id)}</td><td><strong>${esc(vehicleName(item))}</strong></td><td>${esc(item.plate_number)}</td><td class="mono">${esc(item.vin)}</td><td>${rowButton("vehicle",item.id,"Карточка")}</td></tr>`;
    if(tab==="inspections") return `<tr><td>#${esc(item.id)}</td><td>${carCell(vehicleFor(item),item.vehicle_id)}</td><td>${esc(timeText(item.created_at))}</td><td>${progress(item)}</td><td>${statusBadge(item)}</td><td>${inspectionComplete(item) ? resultBadge(conclusionFor(item.id)) : "—"}</td><td>${rowButton("inspection",item.id,inspectionComplete(item)?"Открыть":"Проверить")}</td></tr>`;
    const inspection = byID(data.inspections,item.inspection_id);
    return `<tr><td>#${esc(item.id)}</td><td><strong>ТО #${esc(item.inspection_id)}</strong><small>${esc(vehicleName(inspection && vehicleFor(inspection)))}</small></td><td>${resultBadge(item)}</td><td class="comment">${esc(item.comment)}</td><td>${esc(timeText(item.created_at))}</td><td>${rowButton("inspection",item.inspection_id,"Техосмотр")}</td></tr>`;
  }).join("");
  $("table-count").textContent = loaded[tab] ? `Показано: ${items.length} из ${data[tab].length}` : "Данные ещё не получены";
  $("empty").hidden = items.length > 0;
  $("empty-text").textContent = !loaded[tab] ? "Обновите данные после запуска сервисов." : data[tab].length ? "Измените параметры поиска." : tab==="conclusions" ? "Заключение появится после завершения техосмотра." : "Добавьте первую запись.";
  $("primary-action").disabled = busy || (tab==="inspections" && !loaded.vehicles);
}
const button = (label, action, style="secondary", type="button", disabled=false) =>
  `<button class="button ${style}" type="${type}" data-modal-action="${action}" ${disabled ? "disabled" : ""}>${esc(label)}</button>`;
function showModal(state,title,subtitle,content,actions) {
  modalState=state;
  $("modal-title").textContent=title;
  $("modal-subtitle").textContent=subtitle;
  $("modal-content").innerHTML=content;
  $("modal-actions").innerHTML=actions;
  $("modal-error").hidden=true;
  if(!$("modal").open) $("modal").showModal();
}
function closeModal() {
  if(busy) return;
  $("modal").close();
  modalState=null;
}
function modalError(error) {
  $("modal-error").textContent=error.message || String(error);
  $("modal-error").hidden=false;
}
function setBusy(value) {
  busy=value;
  $("modal-close").disabled=value;
  $("modal-form").querySelectorAll(".modal-actions button").forEach(b=>b.disabled=value);
  if(!value) updateCompleteButton();
  $("primary-action").disabled=value || (tab==="inspections" && !loaded.vehicles);
}
function newVehicle() {
  showModal({type:"vehicle-create"},"Новый автомобиль","Укажите сведения о транспортном средстве.",
    `<div class="field"><label for="vin">VIN</label><input id="vin" name="vin" placeholder="XTA219010N0123456" required minlength="17" maxlength="17" pattern="[A-HJ-NPR-Za-hj-npr-z0-9]{17}" autocomplete="off"><small>17 символов, без I, O и Q.</small></div>
    <div class="field"><label for="plate">Государственный номер</label><input id="plate" name="plate_number" required maxlength="15" placeholder="А123ВС59"></div>
    <div class="fields-two"><div class="field"><label for="brand">Марка</label><input id="brand" name="brand" required maxlength="50" placeholder="Lada"></div><div class="field"><label for="model">Модель</label><input id="model" name="model" required maxlength="50" placeholder="Granta"></div></div>`,
    button("Отмена","close")+button("Зарегистрировать","save","primary","submit"));
}
function newInspection(vehicleID="") {
  if(!data.vehicles.length) { newVehicle(); return; }
  const opts = data.vehicles.map(v=>`<option value="${esc(v.id)}" ${sameID(v.id,vehicleID)?"selected":""}>${esc(vehicleName(v))} — ${esc(v.plate_number)} · ${esc(v.vin)}</option>`).join("");
  showModal({type:"inspection-create"},"Новый техосмотр","Выберите зарегистрированный автомобиль.",
    `<div class="field"><label for="vehicle-id">Автомобиль</label><select id="vehicle-id" name="vehicle_id" required><option value="">Выберите автомобиль</option>${opts}</select></div><p class="hint">Будет создан черновик. Затем заполните результаты пяти проверок.</p>`,
    button("Отмена","close")+button("Создать черновик","save","primary","submit"));
}
async function openVehicle(id) {
  const car=await request("inspection","/vehicles/"+encodeURIComponent(id));
  showModal({type:"vehicle-detail",car},"Карточка автомобиля",`Автомобиль #${car.id}`,
    `<div class="detail-card"><p><strong>${esc(vehicleName(car))}</strong></p><p>Госномер: ${esc(car.plate_number)}</p><p>VIN: <span class="mono">${esc(car.vin)}</span></p></div>`,
    button("Закрыть","close")+button("Создать техосмотр","create-for-car","primary"));
}
function showInspection(item) {
  const car=vehicleFor(item);
  const completed=inspectionComplete(item);
  const result=conclusionFor(item.id);
  const fields=checks.map(([key,label]) => completed ? `<div class="check-row"><span>${esc(label)}</span>${item[key]===true?badge("Исправно","good"):item[key]===false?badge("Неисправно","bad"):badge("Не проверено")}</div>`
    : `<div class="check-row"><span id="label-${key}">${esc(label)}</span><div class="radio-group" role="group" aria-labelledby="label-${key}"><label><input type="radio" name="${key}" value="true" required ${item[key]===true?"checked":""}><span class="yes">Исправно</span></label><label><input type="radio" name="${key}" value="false" required ${item[key]===false?"checked":""}><span class="no">Неисправно</span></label></div></div>`).join("");
  const summary=completed ? `<div class="detail-card"><p><strong>Заключение</strong> ${resultBadge(result)}</p><p>${esc(result?.comment || "Ожидается автоматическое формирование через Kafka. Если заключение не появилось, запросите его вручную.")}</p></div>`
    : `<p class="hint">Сохраните все пять результатов, затем завершите техосмотр. После завершения изменение проверок недоступно.</p>`;
  showModal({type:"inspection-detail",item},`Техосмотр #${item.id}`,vehicleName(car),
    `<div class="detail-card"><p>${esc(car?.plate_number || "Автомобиль #"+item.vehicle_id)} · ${statusBadge(item)}</p><p>Создан: ${esc(timeText(item.created_at))}</p>${completed?`<p>Завершён: ${esc(timeText(item.completed_at))}</p>`:""}</div><div>${fields}</div>${summary}`,
    button("Закрыть","close")+(completed ? (!result?button("Сформировать вручную","generate","primary"):"") : button("Сохранить проверки","save","secondary","submit")+button("Завершить техосмотр","complete","primary","button",filled(item)!==5)));
  updateCompleteButton();
}
async function openInspection(id) {
  const item=await request("inspection","/inspections/"+encodeURIComponent(id));
  showInspection(item);
}
function updateCompleteButton() {
  const finish=$("modal-actions").querySelector('[data-modal-action="complete"]');
  if(!finish || !modalState?.item) return;
  const form=new FormData($("modal-form"));
  finish.disabled=busy || !checks.every(([key]) => typeof modalState.item[key]==="boolean" && form.get(key)===String(modalState.item[key]));
}
async function modalTask(task) {
  if(busy) return;
  setBusy(true);
  $("modal-error").hidden=true;
  try { await task(); }
  catch(error) { modalError(error); }
  finally { setBusy(false); }
}
async function submitModal() {
  if(!modalState || !$("modal-form").reportValidity()) return;
  const form=new FormData($("modal-form"));
  await modalTask(async()=>{
    if(modalState.type==="vehicle-create") {
      const vehicle=await request("inspection","/vehicles","POST",{
        vin:String(form.get("vin")).trim().toUpperCase(), plate_number:String(form.get("plate_number")).trim(),
        brand:String(form.get("brand")).trim(), model:String(form.get("model")).trim()
      });
      await afterMutation();
      $("modal").close();modalState=null;
      chooseTab("vehicles");notify(`Автомобиль #${vehicle.id} зарегистрирован.`);
    } else if(modalState.type==="inspection-create") {
      const inspection=await request("inspection","/inspections","POST",{vehicle_id:String(form.get("vehicle_id"))});
      await afterMutation();
      chooseTab("inspections");showInspection(inspection);notify(`Черновик #${inspection.id} создан.`);
    } else if(modalState.type==="inspection-detail" && !inspectionComplete(modalState.item)) {
      if(!checks.every(([key])=>["true","false"].includes(form.get(key)))) throw new Error("Заполните все проверки.");
      const body=Object.fromEntries(checks.map(([key])=>[key,form.get(key)==="true"]));
      const updated=await request("inspection",`/inspections/${encodeURIComponent(modalState.item.id)}/checks`,"PUT",body);
      await afterMutation();showInspection(updated);notify("Результаты проверок сохранены.");
    }
  });
}
async function completeInspection() {
  if(!modalState?.item || !confirm("Завершить техосмотр? После завершения результаты нельзя будет изменить.")) return;
  await modalTask(async()=>{
    const id=modalState.item.id;
    await request("inspection",`/inspections/${encodeURIComponent(id)}/complete`,"POST");
    await afterMutation();$("modal").close();modalState=null;chooseTab("inspections");
    notify(`Техосмотр #${id} завершён. Ожидается заключение.`);
  });
}
async function manualGenerate() {
  await modalTask(async()=>{
    const id=modalState.item.id;
    const result=await request("conclusion","/conclusions/generate","POST",{inspection_id:String(id)});
    await afterMutation();
    if(!conclusionFor(id)) data.conclusions.push(result);
    showInspection(modalState.item);render();notify("Заключение сформировано.");
  });
}
document.querySelectorAll(".nav-button").forEach(b=>b.addEventListener("click",()=>chooseTab(b.dataset.tab)));
$("search").addEventListener("input",render);
$("status-filter").addEventListener("change",render);
$("refresh").addEventListener("click",()=>refreshData());
$("primary-action").addEventListener("click",()=>tab==="vehicles"?newVehicle():newInspection());
$("table-body").addEventListener("click",async event=>{
  const target=event.target.closest("[data-action]");
  if(!target||target.disabled) return;
  target.disabled=true;
  try {
    if(target.dataset.action==="vehicle") await openVehicle(target.dataset.id);
    else if(target.dataset.action==="inspection") await openInspection(target.dataset.id);
  } catch(error) { notify(error.message,true); }
  finally { target.disabled=false; }
});
$("modal-form").addEventListener("submit",event=>{event.preventDefault();submitModal();});
$("modal-form").addEventListener("change",updateCompleteButton);
$("modal-close").addEventListener("click",closeModal);
$("modal").addEventListener("cancel",event=>{event.preventDefault();closeModal();});
$("modal-actions").addEventListener("click",event=>{
  const target=event.target.closest("[data-modal-action]");
  if(!target||target.disabled||busy) return;
  switch(target.dataset.modalAction) {
    case "close":closeModal();break;
    case "create-for-car":newInspection(modalState.car.id);break;
    case "complete":completeInspection();break;
    case "generate":manualGenerate();break;
  }
});
chooseTab("inspections");
refreshData(true);
// Poll only health endpoints, even when there are no pending inspections.
setInterval(() => { if (!document.hidden) refreshHealth(); }, 5000);
setInterval(async()=>{
  if (busy || document.hidden || !data.inspections.some(i=>inspectionComplete(i)&&!conclusionFor(i.id))) return;
  await refreshData(true);
  // A read-only completed inspection can update in place; never replace an edited draft.
  if (!busy && modalState?.type === "inspection-detail" && inspectionComplete(modalState.item) &&
      conclusionFor(modalState.item.id) && $("modal-actions").querySelector('[data-modal-action="generate"]')) {
    showInspection(modalState.item);
  }
},4000);
