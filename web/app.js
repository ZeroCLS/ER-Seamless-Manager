"use strict";

const el = id => document.getElementById(id);
const token = document.querySelector('meta[name="manager-token"]').content;
let state;
let busy = false;
let settingsDirty = false;

function field(tag, text) {
  const node = document.createElement(tag);
  if (text !== undefined) node.textContent = text;
  return node;
}

function notice(message, error = false) {
  el("notice").textContent = message;
  el("notice").hidden = !message;
  el("notice").classList.toggle("error", error);
}

function showSavePaths() {
  const pair = state?.SaveCopies?.[el("save-copy-choice").value];
  const lines = el("save-paths");
  lines.replaceChildren();
  if (!pair) return;
  for (const [label, path] of [["From", pair.Source], ["To", pair.Destination]]) {
    lines.append(field("small", label + " · " + path));
  }
  if (pair.Replace) lines.append(field("small", "The existing co-op save will be backed up before replacement."));
}

function render(previousProfile) {
  el("folder").value = state.Game;
  el("games").replaceChildren(...(state.Games || []).map(game => {
    const option = field("option");
    option.value = game;
    return option;
  }));
  el("status").textContent = state.Status;
  el("installed").textContent = state.Installed || (state.Status === "Installed" ? "Unknown" : "—");
  el("latest").textContent = state.ReleaseTitle && state.ReleaseTitle !== state.Latest
    ? state.ReleaseTitle + " · " + state.Latest : state.Latest || "—";
  const installed = state.Status === "Installed";
  el("install").textContent = !installed ? "Install" : !state.Installed ? "Install release over existing mod"
    : state.Installed === state.Latest ? "Reinstall" : "Install upstream release";

  const profiles = el("profiles");
  profiles.replaceChildren();
  const placeholder = new Option(state.Profiles?.length ? "Choose a Steam account" : "No Steam accounts found", "");
  profiles.add(placeholder);
  for (const profile of state.Profiles || []) {
    const account = profile.split(/[/\\]/).at(-2);
    profiles.add(new Option("Account " + account + " · " + profile, profile));
  }
  profiles.value = (state.Profiles || []).includes(previousProfile) ? previousProfile : state.Profile;
  el("steam-help").textContent = state.Platform === "linux"
    ? "Exit Steam before adding the shortcut. After reopening Steam, select Proton in the shortcut’s Compatibility settings."
    : "Exit Steam before adding the shortcut. Reopen Steam to see it in your library.";

  const saveSelect = el("save-copy-choice");
  const saves = state.SaveCopies || [];
  saveSelect.replaceChildren(new Option("Choose a save", ""));
  saves.forEach((pair, index) => {
    const account = pair.Source.split(/[/\\]/).at(-2);
    saveSelect.add(new Option("Steam ID " + account + " · " + pair.Destination, index));
  });
  if (saves.length === 1) saveSelect.value = "0";
  el("save-choices").hidden = !saves.length;
  el("save-copy-help").textContent = state.SaveHelp || "Exit Elden Ring before copying your characters.";
  showSavePaths();

  settingsDirty = false;
  el("fields").replaceChildren();
  const options = state.Settings || [];
  el("settings-help").textContent = state.SettingsError || (options.length ? "" : "Select a folder with a Seamless Co-op settings file.");
  let section, group;
  for (const option of options) {
    if (section !== option.Section) {
      section = option.Section;
      group = field("fieldset");
      group.append(field("legend", section));
      el("fields").append(group);
    }
    const label = field("label", option.Key.replaceAll("_", " "));
    const input = field("input");
    input.name = option.ID;
    input.value = option.Value;
    input.type = option.Key.toLowerCase() === "cooppassword" ? "password" : "text";
    input.autocomplete = "off";
    label.append(input);
    if (option.Help) label.append(field("small", option.Help));
    group.append(label);
  }
}

function controls() {
  for (const input of document.querySelectorAll("form input, form button")) input.disabled = busy;
  el("check").disabled = busy;
  el("install").disabled = busy || !state?.Game || !state?.Latest;
  el("profiles").disabled = busy || !state?.Profiles?.length;
  el("shortcut").disabled = busy || !el("profiles").value || state?.Status !== "Installed";
  el("rescan-saves").disabled = busy;
  el("save-copy-choice").disabled = busy;
  el("copy-save").disabled = busy || el("save-copy-choice").value === "";
  el("save").disabled = busy || !state?.Settings?.length;
}

async function request(body) {
  if (busy) return;
  const profile = el("profiles").value;
  busy = true;
  controls();
  notice(body?.Action === "install" ? "Downloading and installing the release…" : "Working…");
  try {
    const headers = {"X-Manager-Token": token};
    const response = await fetch("/api", body
      ? {method: "POST", headers: {...headers, "Content-Type": "application/json"}, body: JSON.stringify(body)}
      : {headers});
    if (!response.ok) throw new Error(await response.text());
    const result = await response.json();
    if (!result.Error || !state) {
      state = result.State;
      render(profile);
    }
    notice(result.Error || result.Message, Boolean(result.Error));
  } catch (error) {
    notice(error.message, true);
  } finally {
    busy = false;
    controls();
  }
}

function showSettings(show) {
  if (!show && settingsDirty && !confirm("Leave mod settings with unsaved changes?")) return;
  el("overview").hidden = show;
  el("settings").hidden = !show;
  el("overview-tab").setAttribute("aria-pressed", !show);
  el("settings-tab").setAttribute("aria-pressed", show);
}

el("overview-tab").onclick = () => showSettings(false);
el("settings-tab").onclick = () => showSettings(true);
el("profiles").onchange = controls;
el("save-copy-choice").onchange = () => { showSavePaths(); controls(); };
el("rescan-saves").onclick = () => request({Action: "rescan-saves"});
el("copy-save").onclick = () => {
  const pair = state?.SaveCopies?.[el("save-copy-choice").value];
  if (!pair) return;
  const prompt = pair.Replace
    ? "Back up and replace the co-op save at:\n" : "Create a co-op save at:\n";
  if (confirm(prompt + pair.Destination)) {
    request({Action: "copy-save", Source: pair.Source, Path: pair.Destination, Replace: pair.Replace});
  }
};
el("folder-form").onsubmit = event => {
  event.preventDefault();
  request({Action: "select", Path: el("folder").value});
};
el("check").onclick = () => request({Action: "check"});
el("install").onclick = () => {
  if (confirm("Install " + state.Latest + " into " + state.Game + "? Close Elden Ring before continuing.")) {
    request({Action: "install", Tag: state.Latest});
  }
};
el("shortcut").onclick = () => request({Action: "shortcut", Path: el("profiles").value});
el("fields").oninput = () => { settingsDirty = true; };
el("settings-form").onsubmit = event => {
  event.preventDefault();
  const values = Object.fromEntries(new FormData(event.currentTarget));
  request({Action: "save", Values: values});
};
request();
