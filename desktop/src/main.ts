// Desktop frontend for the WARP client. Communicates with the Go networking
// engine through Tauri commands / the Go sidecar backend.
import { invoke } from "@tauri-apps/api/tauri"

const statusEl = document.getElementById("status")
const connectBtn = document.getElementById("connect")
const disconnectBtn = document.getElementById("disconnect")
const diagEl = document.getElementById("diagnostics")

function setStatus(text: string) {
  if (statusEl) statusEl.textContent = text
}

async function refreshStatus() {
  try {
    const state: string = await invoke("vpn_status")
    setStatus(state)
  } catch (e) {
    setStatus("error: " + String(e))
  }
}

async function refreshDiagnostics() {
  try {
    const report: string = await invoke("vpn_diagnostics")
    if (diagEl) diagEl.textContent = report
  } catch (e) {
    if (diagEl) diagEl.textContent = "diagnostics unavailable: " + String(e)
  }
}

if (connectBtn) {
  connectBtn.addEventListener("click", async () => {
    try {
      await invoke("vpn_connect")
      await refreshStatus()
      await refreshDiagnostics()
    } catch (e) {
      alert("connect failed: " + String(e))
    }
  })
}

if (disconnectBtn) {
  disconnectBtn.addEventListener("click", async () => {
    try {
      await invoke("vpn_disconnect")
      await refreshStatus()
      await refreshDiagnostics()
    } catch (e) {
      alert("disconnect failed: " + String(e))
    }
  })
}

refreshStatus()
refreshDiagnostics()
