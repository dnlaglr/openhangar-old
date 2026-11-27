import { contextBridge, ipcRenderer } from "electron";

contextBridge.exposeInMainWorld("hangar", {
  pickFolder: (): Promise<string | null> => ipcRenderer.invoke("dialog:pick-folder"),
});
