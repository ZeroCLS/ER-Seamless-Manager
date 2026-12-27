"use strict";

const el = id => document.getElementById(id);
const bridge = () => window.go.main.Desktop;
const drafts = new Map();
let state;
let busy = false;
let nextAction;

const views = {
  setup: ["Set up Seamless Co-op", "Find your copy of Elden Ring and install the mod."],
  settings: ["Mod settings", "Choose a shared password and adjust the options shipped with your version of the mod."],
  saves: ["Save files", "Bring your vanilla characters into Seamless Co-op."],
  steam: ["Steam shortcut", "Set up Steam to launch Elden Ring Seamless Co-op."],
};

function showView(id) {
  for (const node of document.querySelectorAll(".view")) node.hidden = node.id !== id;
  for (const button of document.querySelectorAll("nav [data-view]")) {
    if (button.dataset.view === id) button.setAttribute("aria-current", "page");
    else button.removeAttribute("aria-current");
  }
  [el("heading").textContent, el("description").textContent] = views[id];
  window.scrollTo(0, 0);
}

function notice(message, error = false) {
  el("notice").textContent = message;
  el("notice").hidden = !message;
  el("notice").classList.toggle("error", error);
}

function element(tag, text) {
  const node = document.createElement(tag);
  if (text !== undefined) node.textContent = text;
  return node;
}

function choices(id, values, prompt) {
  const select = el(id);
  const previous = select.value;
  select.replaceChildren(new Option(prompt, ""), ...values.map(([label, value]) => new Option(label, value)));
  if (values.length === 1) select.value = values[0][1];
  else if (values.some(([, value]) => value === previous)) select.value = previous;
}

function currentSave() {
  const key = el("save-choice").value;
  return (state?.SaveCopies || []).find(pair => JSON.stringify([pair.Source, pair.Destination]) === key);
}

function showSave() {
  const pair = currentSave();
  el("save-paths").hidden = !pair;
  if (pair) {
    el("source").textContent = pair.Source;
    el("destination").textContent = pair.Destination;
  }
  controls();
}

function render(resetFolder) {
  if (resetFolder) {
    el("folder").value = state.Game;
    el("find-game").hidden = Boolean(state.Game);
  }
  el("change-folder").hidden = !state.Game || !el("find-game").hidden;
  const installed = state.Status === "Installed";
  for (const id of ["setup-password", "setup-saves", "setup-launch"]) el(id).hidden = !installed;
  el("launch-help").hidden = state.Platform !== "linux";
  el("launch-steam").hidden = state.Platform !== "linux";
  el("libraries").replaceChildren(...(state.Games || []).map(game => new Option(game)));
  el("status").textContent = state.Status;
  el("status").classList.toggle("ok", state.Status === "Installed");
  el("installed").textContent = state.Installed || (state.Status === "Installed" ? "Unknown" : "—");
  el("latest").textContent = state.ReleaseTitle || state.Latest || "—";
  el("install").textContent = state.Status !== "Installed" ? "Install mod"
    : state.Installed && state.Installed === state.Latest ? "Reinstall mod" : "Install release";

  const settings = state.Settings || [];
  el("fields").replaceChildren();
  el("settings-help").textContent = state.SettingsError || "Install the mod to see its settings here.";
  el("settings-help").hidden = settings.length > 0;
  el("settings-actions").hidden = !settings.length;
  let group, section;
  for (const option of settings) {
    if (section !== option.Section) {
      section = option.Section;
      group = element("fieldset");
      group.append(element("legend", section));
      el("fields").append(group);
    }
    const label = element("label", option.Key.toLowerCase() === "cooppassword" ? "Co-op password" : option.Key.replaceAll("_", " "));
    const input = element("input");
    input.type = option.Key.toLowerCase() === "cooppassword" ? "password" : "text";
    input.autocomplete = "off";
    input.value = drafts.get(option.ID) ?? option.Value;
    input.oninput = () => {
      if (input.value === option.Value) drafts.delete(option.ID);
      else drafts.set(option.ID, input.value);
      el("dirty").hidden = !drafts.size;
    };
    label.append(input);
    if (option.Help) label.append(element("small", option.Help));
    group.append(label);
  }
  el("dirty").hidden = !drafts.size;

  const saves = state.SaveCopies || [];
  el("save-options").hidden = !saves.length;
  el("save-help").textContent = state.SaveHelp ||
    "Exit Elden Ring before copying. The manager backs up an existing co-op save before replacing it.";
  choices("save-choice", saves.map(pair => [pair.Destination, JSON.stringify([pair.Source, pair.Destination])]), "Choose a save");
  el("proton-step").hidden = state.Platform !== "linux";
  const profiles = state.Profiles || [];
  choices("profile", profiles.map(path => ["Account " + path.split(/[/\\]/).at(-2) + " · " + path, path]), profiles.length ? "Choose a Steam account" : "No Steam accounts found");
  showSave();
}

function controls() {
  for (const input of document.querySelectorAll("main button, main input, main select")) input.disabled = busy;
  el("launch").disabled = busy || state?.Status !== "Installed";
  el("install").disabled = busy || !state?.Latest || !state?.Game;
  el("save").disabled = busy || !state?.Settings?.length;
  el("copy").disabled = busy || !currentSave();
  el("shortcut").disabled = busy || state?.Status !== "Installed" || !el("profile").value;
}

async function run(action, fields = {}, message = "Working…") {
  if (busy || !state) return;
  busy = true;
  controls();
  notice(message);
  try {
    const result = await bridge().Action({Action: action, ...fields});
    state = result.State;
    if (["select", "save", "install"].includes(action)) drafts.clear();
    if (["select", "launch"].includes(action)) el("launch-password").value = "";
    if (action === "launch") drafts.delete("password.cooppassword");
    render(action === "select");
    notice(result.Message || (action === "rescan-saves" ? "Save locations refreshed." : ""));
  } catch (error) {
    notice(error.message || String(error), true);
  } finally {
    busy = false;
    controls();
  }
}

function confirmAction(title, message, label, action) {
  el("confirm-title").textContent = title;
  el("confirm-message").textContent = message;
  el("confirm-action").textContent = label;
  nextAction = action;
  el("confirm").returnValue = "";
  el("confirm").showModal();
}

function selectFolder(path) {
  const action = () => run("select", {Path: path}, "Checking your game folder…");
  if (drafts.size) confirmAction("Switch game folders?", "Unsaved mod settings will be discarded.", "Switch folders", action);
  else action();
}

for (const button of document.querySelectorAll("[data-view]")) button.onclick = () => showView(button.dataset.view);
el("confirm").onclose = () => {
  if (el("confirm").returnValue === "accept") nextAction();
};
el("folder-form").onsubmit = event => {
  event.preventDefault();
  selectFolder(el("folder").value);
};
el("change-folder").onclick = () => {
  el("find-game").hidden = false;
  el("change-folder").hidden = true;
  el("folder").focus();
};
el("browse").onclick = async () => {
  try {
    const path = await bridge().ChooseFolder();
    if (path) selectFolder(path);
  } catch (error) {
    notice(error.message || String(error), true);
  }
};
el("check").onclick = () => run("check", {}, "Checking the upstream release…");
el("install").onclick = () => confirmAction(
  "Install Seamless Co-op " + state.Latest + "?",
  "Exit Elden Ring before continuing. Previous mod files are backed up and matching saved settings are carried over." +
    (drafts.size ? " Unsaved settings on the Mod settings tab will be discarded." : ""),
  "Install", () => run("install", {Tag: state.Latest}, "Downloading and installing the release…"),
);
el("settings-form").onsubmit = event => {
  event.preventDefault();
  run("save", {Values: Object.fromEntries(drafts)}, "Saving settings…");
};
el("rescan").onclick = () => run("rescan-saves", {}, "Looking for saves…");
el("save-choice").onchange = showSave;
el("copy").onclick = () => {
  const pair = currentSave();
  if (!pair) return;
  confirmAction(
    pair.Replace ? "Back up and replace co-op save?" : "Copy vanilla characters?",
    state.Flatpak ? "Exit Elden Ring first. Continue only once the game is closed. Copy to " + pair.Destination : pair.Destination,
    "Copy save",
    () => run("copy-save", {
      Source: pair.Source, Path: pair.Destination, Replace: pair.Replace, ConfirmedClosed: state.Flatpak,
    }, "Copying save…"),
  );
};
el("launch").onclick = () => {
  const password = el("launch-password").value;
  const action = () => run("launch", {Password: password}, "Launching Seamless Co-op…");
  if (drafts.has("password.cooppassword")) {
    confirmAction("Launch with the setup password?", "Your password edit in Mod settings has not been saved.", "Launch game", action);
  } else {
    action();
  }
};
el("profile").onchange = controls;
el("shortcut").onclick = () => {
  const path = el("profile").value;
  const action = () => run("shortcut", {Path: path, ConfirmedClosed: state.Flatpak}, "Adding Steam shortcut…");
  if (state.Flatpak) {
    confirmAction("Is Steam fully closed?", "In Steam, choose Steam → Exit. Continue only once Steam has completely closed.", "Add non-Steam game", action);
  } else {
    action();
  }
};

(async () => {
  busy = true;
  controls();
  notice("Looking for Elden Ring…");
  try {
    state = await bridge().Snapshot();
    render(true);
    notice("");
  } catch (error) {
    notice(error.message || String(error), true);
  } finally {
    busy = false;
    controls();
  }
})();
