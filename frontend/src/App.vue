<template>
  <div class="app">
    <aside class="sidebar">
      <h1>Container Desktop</h1>
      <nav class="nav">
        <button
          v-for="item in nav"
          :key="item"
          :class="{ active: active === item }"
          @click="active = item"
        >
          {{ item }}
        </button>
      </nav>
    </aside>

    <main class="content">
      <header class="header">
        <div>
          <h2>{{ active }}</h2>
          <p v-if="active === 'Overview'">Unified view for Docker Desktop and Colima.</p>
        </div>
        <button class="primary" @click="refreshActive">Refresh</button>
      </header>

      <section v-if="active === 'Overview'" @click="closeMenu">
        <div class="cards">
          <div class="card">
            <h3>Engine</h3>
            <p><span class="badge">{{ selectedEngine || 'auto-detect' }}</span></p>
            <label class="field">
              <span>Context</span>
              <select v-model="selectedEngine" @change="applyEngine">
                <option value="">Auto</option>
                <option v-for="engine in engines" :key="engine.id" :value="engine.id">
                  {{ engine.id }} ({{ engine.kind }})
                </option>
              </select>
            </label>
          </div>
          <div class="card">
            <h3>Containers</h3>
            <p>Running: {{ runningCount }}</p>
            <p>Stopped: {{ stoppedCount }}</p>
          </div>
          <div class="card">
            <h3>Images</h3>
            <p>Total: {{ images.length }}</p>
          </div>
          <div class="card">
            <h3>Quick Actions</h3>
            <label class="field">
              <span>Container</span>
              <select v-model="quickContainerId">
                <option value="">Select a container</option>
                <option v-for="container in containers" :key="container.id" :value="container.id">
                  {{ container.name }}
                </option>
              </select>
            </label>
            <div class="actions">
              <button class="btn" @click="startContainer(quickContainerId)" :disabled="!quickContainerId">Start</button>
              <button class="btn" @click="stopContainer(quickContainerId)" :disabled="!quickContainerId">Stop</button>
              <button class="btn" @click="restartContainer(quickContainerId)" :disabled="!quickContainerId">Restart</button>
            </div>
          </div>
        </div>
        <div class="card" style="margin-top: 20px;">
          <div class="section-header">
            <h3>Recent Containers</h3>
            <button class="btn" @click="active = 'Containers'">View All</button>
          </div>
          <table class="table">
            <thead>
              <tr>
                <th></th>
                <th>Name</th>
                <th>Status</th>
                <th>Image</th>
                <th>CPU</th>
                <th>Memory</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="container in containers.slice(0, 5)" :key="container.id">
                <td>
                  <input type="checkbox" v-model="selectedContainerIds" :value="container.id" />
                </td>
                <td>{{ container.name }}</td>
                <td>
                  <span class="status-dot" :class="statusClass(container.status)"></span>
                  {{ container.status }}
                </td>
                <td>{{ container.image }}</td>
                <td>{{ stats[container.id]?.cpu || "-" }}</td>
                <td>{{ stats[container.id]?.mem || "-" }}</td>
                <td>
                  <div class="menu-wrapper" @click.stop>
                    <button class="btn" @click="toggleMenu('container', container.id)">Actions</button>
                    <div v-if="isMenuOpen('container', container.id)" class="menu">
                      <button class="menu-item" @click="startContainer(container.id)">Start</button>
                      <button class="menu-item" @click="stopContainer(container.id)">Stop</button>
                      <button class="menu-item" @click="restartContainer(container.id)">Restart</button>
                      <button class="menu-item" @click="openLogs(container.id)">Logs</button>
                      <button class="menu-item" @click="openExec(container.id)">Exec</button>
                      <button class="menu-item" @click="openEnv(container.id)">Env</button>
                      <button class="menu-item" @click="openDetails(container.id)">Details</button>
                      <button class="menu-item danger" @click="confirmRemoveContainer(container.id)">Remove</button>
                    </div>
                  </div>
                </td>
              </tr>
              <tr v-if="containers.length === 0">
                <td colspan="7">No containers found.</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="card" style="margin-top: 20px;">
          <h3>Engines</h3>
          <table class="table">
            <thead>
              <tr>
                <th>Context</th>
                <th>Kind</th>
                <th>Active</th>
                <th>Description</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="engine in engines" :key="engine.id">
                <td>{{ engine.id }}</td>
                <td>{{ engine.kind }}</td>
                <td>{{ engine.active ? 'Yes' : 'No' }}</td>
                <td>{{ engine.description }}</td>
              </tr>
              <tr v-if="engines.length === 0">
                <td colspan="4">No engines found.</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="notice" v-if="error">
          {{ error }}
        </div>
      </section>

      <section v-if="active === 'Containers'" @click="closeMenu">
        <div class="section-header">
          <div class="filters">
            <input v-model="containerFilter" placeholder="Filter containers..." />
          </div>
          <div class="actions">
            <button class="btn" @click="selectAllContainers">Select All</button>
            <button class="btn" @click="clearContainerSelection">Clear</button>
            <button class="btn" @click="startSelectedContainers" :disabled="selectedContainerIds.length === 0">
              Start Selected
            </button>
            <button class="btn" @click="stopSelectedContainers" :disabled="selectedContainerIds.length === 0">
              Stop Selected
            </button>
            <button class="btn" @click="restartSelectedContainers" :disabled="selectedContainerIds.length === 0">
              Restart Selected
            </button>
            <button class="btn danger" @click="confirmRemoveSelectedContainers" :disabled="selectedContainerIds.length === 0">
              Remove Selected
            </button>
          </div>
        </div>
        <div class="split">
          <div class="pane">
            <table class="table">
              <thead>
                <tr>
                  <th></th>
                  <th @click="changeSort('container', 'name')" class="sortable">
                    Name <span class="sort-indicator">{{ sortIndicator('container', 'name') }}</span>
                  </th>
                  <th @click="changeSort('container', 'image')" class="sortable">
                    Image <span class="sort-indicator">{{ sortIndicator('container', 'image') }}</span>
                  </th>
                  <th @click="changeSort('container', 'status')" class="sortable">
                    Status <span class="sort-indicator">{{ sortIndicator('container', 'status') }}</span>
                  </th>
                  <th>CPU</th>
                  <th>Memory</th>
                  <th>Ports</th>
                  <th @click="changeSort('container', 'created')" class="sortable">
                    Created <span class="sort-indicator">{{ sortIndicator('container', 'created') }}</span>
                  </th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="container in filteredContainers" :key="container.id">
                  <td>
                    <input type="checkbox" v-model="selectedContainerIds" :value="container.id" />
                  </td>
                  <td>{{ container.name }}</td>
                  <td>{{ container.image }}</td>
                  <td>
                    <span class="status-dot" :class="statusClass(container.status)"></span>
                    {{ container.status }}
                  </td>
                  <td>{{ stats[container.id]?.cpu || "-" }}</td>
                  <td>{{ stats[container.id]?.mem || "-" }}</td>
                  <td>{{ container.ports }}</td>
                  <td>{{ container.created }}</td>
                  <td>
                    <div class="menu-wrapper" @click.stop>
                      <button class="btn" @click="toggleMenu('container', container.id)">Actions</button>
                      <div v-if="isMenuOpen('container', container.id)" class="menu">
                        <button class="menu-item" @click="startContainer(container.id)">Start</button>
                        <button class="menu-item" @click="stopContainer(container.id)">Stop</button>
                        <button class="menu-item" @click="restartContainer(container.id)">Restart</button>
                        <button class="menu-item" @click="openLogs(container.id)">Logs</button>
                        <button class="menu-item" @click="openExec(container.id)">Exec</button>
                        <button class="menu-item" @click="openEnv(container.id)">Env</button>
                        <button class="menu-item" @click="openDetails(container.id)">Details</button>
                        <button class="menu-item danger" @click="confirmRemoveContainer(container.id)">Remove</button>
                      </div>
                    </div>
                  </td>
                </tr>
                <tr v-if="filteredContainers.length === 0">
                  <td colspan="9">No containers found.</td>
                </tr>
              </tbody>
            </table>
          </div>
          <aside class="drawer" v-if="detailsContainerId">
            <div class="drawer-header">
              <h3>Container Details</h3>
              <button class="btn" @click="closeDetails">Close</button>
            </div>
            <div class="drawer-body">
              <p><strong>ID:</strong> {{ detailsContainerId }}</p>
              <p><strong>Name:</strong> {{ detailsContainer?.name }}</p>
              <p><strong>Image:</strong> {{ detailsContainer?.image }}</p>
              <p><strong>Status:</strong> {{ detailsContainer?.status }}</p>
              <p><strong>Ports:</strong> {{ detailsContainer?.ports }}</p>
              <p><strong>Created:</strong> {{ detailsContainer?.created }}</p>
              <div class="actions" style="margin-top: 10px;">
                <button class="btn" @click="refreshDetails" :disabled="detailsLoading">Refresh</button>
                <button class="btn" @click="openLogs(detailsContainerId)">Logs</button>
                <button class="btn" @click="openExec(detailsContainerId)">Exec</button>
                <button class="btn" @click="openEnv(detailsContainerId)">Env</button>
              </div>
              <div class="drawer-json">
                <h4>Inspect JSON</h4>
                <pre>{{ detailsJson }}</pre>
              </div>
            </div>
          </aside>
        </div>
      </section>

      <section v-if="active === 'Images'" @click="closeMenu">
        <div class="section-header">
          <h3>Images</h3>
          <div class="actions">
            <button class="btn" @click="selectAllImages">Select All</button>
            <button class="btn" @click="clearImageSelection">Clear</button>
            <button class="btn danger" @click="confirmRemoveSelectedImages" :disabled="selectedImageIds.length === 0">
              Remove Selected
            </button>
            <button class="btn danger" @click="confirmPruneImages">Prune Unused</button>
          </div>
        </div>
        <table class="table">
          <thead>
            <tr>
              <th></th>
              <th @click="changeSort('image', 'repository')" class="sortable">
                Repository <span class="sort-indicator">{{ sortIndicator('image', 'repository') }}</span>
              </th>
              <th @click="changeSort('image', 'tag')" class="sortable">
                Tag <span class="sort-indicator">{{ sortIndicator('image', 'tag') }}</span>
              </th>
              <th @click="changeSort('image', 'size')" class="sortable">
                Size <span class="sort-indicator">{{ sortIndicator('image', 'size') }}</span>
              </th>
              <th @click="changeSort('image', 'createdSince')" class="sortable">
                Created <span class="sort-indicator">{{ sortIndicator('image', 'createdSince') }}</span>
              </th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="image in sortedImages" :key="image.id">
              <td>
                <input type="checkbox" v-model="selectedImageIds" :value="image.id" />
              </td>
              <td>{{ image.repository }}</td>
              <td>{{ image.tag }}</td>
              <td>{{ image.size }}</td>
              <td>{{ image.createdSince }}</td>
              <td>
                <div class="menu-wrapper" @click.stop>
                  <button class="btn" @click="toggleMenu('image', image.id)">Actions</button>
                  <div v-if="isMenuOpen('image', image.id)" class="menu">
                    <button class="menu-item danger" @click="confirmRemoveImage(image.id)">Remove</button>
                  </div>
                </div>
              </td>
            </tr>
            <tr v-if="images.length === 0">
              <td colspan="6">No images found.</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="active === 'Volumes'" @click="closeMenu">
        <div class="section-header">
          <h3>Volumes</h3>
          <div class="actions">
            <button class="btn" @click="selectAllVolumes">Select All</button>
            <button class="btn" @click="clearVolumeSelection">Clear</button>
            <button class="btn danger" @click="confirmRemoveSelectedVolumes" :disabled="selectedVolumeNames.length === 0">
              Remove Selected
            </button>
            <button class="btn danger" @click="confirmPruneVolumes">Prune Unused</button>
          </div>
        </div>
        <table class="table">
          <thead>
            <tr>
              <th></th>
              <th @click="changeSort('volume', 'name')" class="sortable">
                Name <span class="sort-indicator">{{ sortIndicator('volume', 'name') }}</span>
              </th>
              <th @click="changeSort('volume', 'driver')" class="sortable">
                Driver <span class="sort-indicator">{{ sortIndicator('volume', 'driver') }}</span>
              </th>
              <th @click="changeSort('volume', 'mountpoint')" class="sortable">
                Mountpoint <span class="sort-indicator">{{ sortIndicator('volume', 'mountpoint') }}</span>
              </th>
              <th @click="changeSort('volume', 'createdAt')" class="sortable">
                Created <span class="sort-indicator">{{ sortIndicator('volume', 'createdAt') }}</span>
              </th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="volume in sortedVolumes" :key="volume.name">
              <td>
                <input type="checkbox" v-model="selectedVolumeNames" :value="volume.name" />
              </td>
              <td>{{ volume.name }}</td>
              <td>{{ volume.driver }}</td>
              <td>{{ volume.mountpoint }}</td>
              <td>{{ volume.createdAt }}</td>
              <td>
                <div class="menu-wrapper" @click.stop>
                  <button class="btn" @click="toggleMenu('volume', volume.name)">Actions</button>
                  <div v-if="isMenuOpen('volume', volume.name)" class="menu">
                    <button class="menu-item danger" @click="confirmRemoveVolume(volume.name)">Remove</button>
                  </div>
                </div>
              </td>
            </tr>
            <tr v-if="volumes.length === 0">
              <td colspan="6">No volumes found.</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="active === 'Logs'">
        <div class="field">
          <span>Container</span>
          <select v-model="selectedContainer">
            <option value="">Select a container</option>
            <option v-for="container in containers" :key="container.id" :value="container.id">
              {{ container.name }}
            </option>
          </select>
        </div>
        <button class="primary" @click="loadLogs">Load Logs</button>
        <pre class="log-box">{{ logs }}</pre>
      </section>

      <section v-if="active === 'Exec'">
        <div class="field">
          <span>Container</span>
          <select v-model="selectedContainer">
            <option value="">Select a container</option>
            <option v-for="container in containers" :key="container.id" :value="container.id">
              {{ container.name }}
            </option>
          </select>
        </div>
        <div class="field">
          <span>Shell</span>
          <input v-model="execShell" placeholder="/bin/sh" />
        </div>
        <div class="actions">
          <button class="btn" @click="startExecSession" :disabled="!selectedContainer">Start Session</button>
          <button class="btn danger" @click="stopExecSession" :disabled="!execSessionId">Stop Session</button>
        </div>
        <div ref="terminalEl" class="terminal"></div>
      </section>

      <section v-if="active === 'Environment'">
        <div class="field">
          <span>Container</span>
          <select v-model="selectedContainer">
            <option value="">Select a container</option>
            <option v-for="container in containers" :key="container.id" :value="container.id">
              {{ container.name }}
            </option>
          </select>
        </div>
        <button class="primary" @click="loadEnv">Load Environment</button>
        <table class="table">
          <thead>
            <tr>
              <th>Key</th>
              <th>Value</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="env in envVars" :key="env.key">
              <td>{{ env.key }}</td>
              <td>{{ env.value }}</td>
            </tr>
            <tr v-if="envVars.length === 0">
              <td colspan="2">No environment variables loaded.</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="active === 'Maintenance'">
        <div class="card">
          <h3>Cleanup</h3>
          <p>Remove unused containers, images, and volumes.</p>
          <div class="actions">
            <button class="btn danger" @click="confirmPruneContainers">Prune Containers</button>
            <button class="btn danger" @click="confirmPruneImages">Prune Images</button>
            <button class="btn danger" @click="confirmPruneVolumes">Prune Volumes</button>
          </div>
        </div>
        <div class="notice" v-if="error">
          {{ error }}
        </div>
      </section>

      <section v-if="active === 'Settings'">
        <div class="card">
          <h3>Startup</h3>
          <div class="toggle">
            <input type="checkbox" id="autostart" v-model="settings.autoStart" @change="toggleAutoStart" />
            <label for="autostart">Launch at login</label>
          </div>
          <p class="hint">Requires running from a signed .app bundle.</p>
        </div>
        <div class="card">
          <h3>Engine Preference</h3>
          <label class="field">
            <span>Preferred Context</span>
            <select v-model="settings.preferredEngine" @change="saveSettings">
              <option value="">Auto</option>
              <option v-for="engine in engines" :key="engine.id" :value="engine.id">
                {{ engine.id }} ({{ engine.kind }})
              </option>
            </select>
          </label>
        </div>
        <div class="notice" v-if="error">
          {{ error }}
        </div>
      </section>
    </main>
  </div>

  <div v-if="modal.visible" class="modal-backdrop" @click="closeModal">
    <div class="modal" @click.stop>
      <h3>{{ modal.title }}</h3>
      <p>{{ modal.message }}</p>
      <div v-if="confirmRequired" class="field">
        <span>Type {{ confirmRequired }} to confirm</span>
        <input v-model="confirmInput" />
      </div>
      <div class="actions">
        <button class="btn" @click="closeModal">Cancel</button>
        <button class="btn danger" @click="confirmModal" :disabled="confirmRequired && confirmInput !== confirmRequired">
          Confirm
        </button>
      </div>
    </div>
  </div>

  <div class="toasts">
    <div v-for="toast in toasts" :key="toast.id" class="toast">
      <span>{{ toast.message }}</span>
      <div class="actions">
        <button v-if="toast.actionLabel" class="btn" @click="toast.onAction">{{ toast.actionLabel }}</button>
      </div>
    </div>
  </div>

  <div v-if="detailsContainerId && active !== 'Containers'" class="drawer-overlay" @click="closeDetails">
    <aside class="drawer drawer-floating" @click.stop>
      <div class="drawer-header">
        <h3>Container Details</h3>
        <button class="btn" @click="closeDetails">Close</button>
      </div>
      <div class="drawer-body">
        <p><strong>ID:</strong> {{ detailsContainerId }}</p>
        <p><strong>Name:</strong> {{ detailsContainer?.name }}</p>
        <p><strong>Image:</strong> {{ detailsContainer?.image }}</p>
        <p><strong>Status:</strong> {{ detailsContainer?.status }}</p>
        <p><strong>Ports:</strong> {{ detailsContainer?.ports }}</p>
        <p><strong>Created:</strong> {{ detailsContainer?.created }}</p>
        <div class="actions" style="margin-top: 10px;">
          <button class="btn" @click="refreshDetails" :disabled="detailsLoading">Refresh</button>
          <button class="btn" @click="openLogs(detailsContainerId)">Logs</button>
          <button class="btn" @click="openExec(detailsContainerId)">Exec</button>
          <button class="btn" @click="openEnv(detailsContainerId)">Env</button>
        </div>
        <div class="drawer-json">
          <h4>Inspect JSON</h4>
          <pre>{{ detailsJson }}</pre>
        </div>
      </div>
    </aside>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch, nextTick } from "vue";
import { Events } from "@wailsio/runtime";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { filterContainers, sortItems, toggleSort } from "./logic";
import { call } from "./api";

const nav = [
  "Overview",
  "Containers",
  "Images",
  "Volumes",
  "Logs",
  "Exec",
  "Environment",
  "Maintenance",
  "Settings"
];

const active = ref("Overview");
const engines = ref([]);
const selectedEngine = ref("");
const quickContainerId = ref("");
const containerFilter = ref("");
const selectedContainerIds = ref([]);
const containers = ref([]);
const images = ref([]);
const selectedImageIds = ref([]);
const volumes = ref([]);
const selectedVolumeNames = ref([]);
const containerSortKey = ref("name");
const containerSortDir = ref("asc");
const imageSortKey = ref("repository");
const imageSortDir = ref("asc");
const volumeSortKey = ref("name");
const volumeSortDir = ref("asc");
const logs = ref("");
const stats = ref({});
const execShell = ref("/bin/sh");
const execSessionId = ref("");
const terminalEl = ref(null);
const envVars = ref([]);
const selectedContainer = ref("");
const settings = ref({ autoStart: false, preferredEngine: "", dashboardOnStart: false });
const error = ref("");
const modal = ref({ visible: false, title: "", message: "", action: null });
const menu = ref({ type: "", id: "" });
const toasts = ref([]);
const detailsContainerId = ref("");
const detailsJson = ref("");
const detailsLoading = ref(false);
let term;
let fitAddon;
let toastSeq = 0;
let prefsSaveTimer;

const runningCount = computed(() => containers.value.filter((c) => c.status?.toLowerCase().includes("up")).length);
const stoppedCount = computed(() => containers.value.length - runningCount.value);
const filteredContainers = computed(() => {
  return sortItems(
    filterContainers(containers.value, containerFilter.value),
    containerSortKey.value,
    containerSortDir.value
  );
});

const sortedImages = computed(() => sortItems(images.value, imageSortKey.value, imageSortDir.value));
const sortedVolumes = computed(() => sortItems(volumes.value, volumeSortKey.value, volumeSortDir.value));
const detailsContainer = computed(() => {
  return containers.value.find((c) => c.id === detailsContainerId.value);
});

async function refreshActive() {
  error.value = "";
  try {
    switch (active.value) {
      case "Overview":
        await loadEngines();
        await loadContainers();
        await loadImages();
        break;
      case "Containers":
        await loadContainers();
        break;
      case "Images":
        await loadImages();
        break;
      case "Volumes":
        await loadVolumes();
        break;
      case "Logs":
      case "Exec":
      case "Environment":
        await loadContainers();
        break;
      case "Maintenance":
        break;
      case "Settings":
        await loadEngines();
        await loadSettings();
        break;
      default:
        break;
    }
  } catch (err) {
    error.value = err?.message ?? String(err);
  }
}

async function loadEngines() {
  engines.value = await call("app.EngineService.ListEngines");
  if (!selectedEngine.value) {
    selectedEngine.value = settings.value.preferredEngine || "";
  }
}

async function loadContainers() {
  containers.value = await call("app.EngineService.ListContainers");
  await loadStats();
  const valid = new Set(containers.value.map((c) => c.id));
  selectedContainerIds.value = selectedContainerIds.value.filter((id) => valid.has(id));
}

async function loadStats() {
  const list = await call("app.EngineService.ContainerStats");
  const mapped = {};
  for (const item of list) {
    mapped[item.id] = item;
  }
  stats.value = mapped;
}

async function loadImages() {
  images.value = await call("app.EngineService.ListImages");
  const valid = new Set(images.value.map((i) => i.id));
  selectedImageIds.value = selectedImageIds.value.filter((id) => valid.has(id));
}

async function loadVolumes() {
  volumes.value = await call("app.EngineService.ListVolumes");
  const valid = new Set(volumes.value.map((v) => v.name));
  selectedVolumeNames.value = selectedVolumeNames.value.filter((name) => valid.has(name));
}

async function loadLogs() {
  if (!selectedContainer.value) {
    logs.value = "Select a container first.";
    return;
  }
  logs.value = await call("app.EngineService.ContainerLogs", selectedContainer.value, 200);
}

async function loadEnv() {
  if (!selectedContainer.value) {
    envVars.value = [];
    return;
  }
  envVars.value = await call("app.EngineService.ContainerEnv", selectedContainer.value);
}

function openLogs(id) {
  selectedContainer.value = id;
  active.value = "Logs";
  loadLogs();
}

function openExec(id) {
  selectedContainer.value = id;
  active.value = "Exec";
  ensureTerminal();
}

function openEnv(id) {
  selectedContainer.value = id;
  active.value = "Environment";
  loadEnv();
}

function openDetails(id) {
  detailsContainerId.value = id;
  refreshDetails();
}

function closeDetails() {
  detailsContainerId.value = "";
  detailsJson.value = "";
}

async function refreshDetails() {
  if (!detailsContainerId.value) return;
  detailsLoading.value = true;
  try {
    detailsJson.value = await call("app.EngineService.ContainerInspect", detailsContainerId.value);
  } catch (err) {
    error.value = err?.message ?? String(err);
  } finally {
    detailsLoading.value = false;
  }
}

async function startExecSession() {
  if (!selectedContainer.value) {
    return;
  }
  await ensureTerminal();
  term.clear();
  execSessionId.value = await call("app.EngineService.StartExecSession", selectedContainer.value, execShell.value);
  await nextTick();
  fitAddon.fit();
  await resizeExecSession();
}

async function stopExecSession() {
  if (!execSessionId.value) {
    return;
  }
  await call("app.EngineService.CloseExecSession", execSessionId.value);
  execSessionId.value = "";
}

async function resizeExecSession() {
  if (!execSessionId.value || !term) {
    return;
  }
  await call("app.EngineService.ResizeExecSession", execSessionId.value, term.cols, term.rows);
}

async function startContainer(id) {
  await runAction(async () => {
    await startContainerCore(id);
    await loadContainers();
  });
}

async function stopContainer(id) {
  await runAction(async () => {
    await stopContainerCore(id);
    await loadContainers();
  });
}

async function restartContainer(id) {
  await runAction(async () => {
    await restartContainerCore(id);
    await loadContainers();
  });
}

async function removeContainer(id) {
  await runAction(async () => {
    await removeContainerCore(id);
    await loadContainers();
  });
}

async function removeImage(id) {
  await runAction(async () => {
    await removeImageCore(id);
    await loadImages();
  });
}

async function pruneImages() {
  await runAction(async () => {
    await call("app.EngineService.PruneImages");
    await loadImages();
  });
}

async function removeVolume(name) {
  await runAction(async () => {
    await removeVolumeCore(name);
    await loadVolumes();
  });
}

async function pruneVolumes() {
  await runAction(async () => {
    await call("app.EngineService.PruneVolumes");
    await loadVolumes();
  });
}

async function pruneContainers() {
  await runAction(async () => {
    await call("app.EngineService.PruneContainers");
    await loadContainers();
  });
}

function selectAllContainers() {
  selectedContainerIds.value = filteredContainers.value.map((c) => c.id);
}

function clearContainerSelection() {
  selectedContainerIds.value = [];
}

function selectAllImages() {
  selectedImageIds.value = images.value.map((i) => i.id);
}

function clearImageSelection() {
  selectedImageIds.value = [];
}

function selectAllVolumes() {
  selectedVolumeNames.value = volumes.value.map((v) => v.name);
}

function clearVolumeSelection() {
  selectedVolumeNames.value = [];
}

async function applyEngine() {
  await call("app.EngineService.SelectEngine", selectedEngine.value);
  await refreshActive();
}

async function runAction(action) {
  error.value = "";
  try {
    await action();
  } catch (err) {
    error.value = err?.message ?? String(err);
  }
}

async function runBatch(items, action) {
  for (const item of items) {
    await action(item);
  }
}

async function startContainerCore(id) {
  await call("app.EngineService.StartContainer", id);
}

async function stopContainerCore(id) {
  await call("app.EngineService.StopContainer", id);
}

async function restartContainerCore(id) {
  await call("app.EngineService.RestartContainer", id);
}

async function removeContainerCore(id) {
  await call("app.EngineService.RemoveContainer", id, true, false);
}

async function removeImageCore(id) {
  await call("app.EngineService.RemoveImage", id, true);
}

async function removeVolumeCore(name) {
  await call("app.EngineService.RemoveVolume", name);
}

function openModal(title, message, action, requiredText = "") {
  modal.value = { visible: true, title, message, action };
  confirmInput.value = "";
  confirmRequired.value = requiredText;
}

function closeModal() {
  modal.value = { visible: false, title: "", message: "", action: null };
  confirmInput.value = "";
  confirmRequired.value = "";
}

async function confirmModal() {
  if (typeof modal.value.action === "function") {
    await modal.value.action();
  }
  closeModal();
}

function confirmRemoveContainer(id) {
  openModal("Remove Container", "Remove this container? This cannot be undone.", () =>
    scheduleDestructive("Removing container", () => removeContainer(id))
  );
}

function confirmRemoveImage(id) {
  openModal("Remove Image", "Remove this image?", () =>
    scheduleDestructive("Removing image", () => removeImage(id))
  );
}

function confirmPruneImages() {
  openModal("Prune Images", "Prune unused images?", () =>
    scheduleDestructive("Pruning images", () => pruneImages())
  );
}

function confirmRemoveVolume(name) {
  openModal("Remove Volume", "Remove this volume?", () =>
    scheduleDestructive("Removing volume", () => removeVolume(name))
  );
}

function confirmPruneVolumes() {
  openModal("Prune Volumes", "Prune unused volumes?", () =>
    scheduleDestructive("Pruning volumes", () => pruneVolumes())
  );
}

function confirmPruneContainers() {
  openModal("Prune Containers", "Prune stopped containers?", () =>
    scheduleDestructive("Pruning containers", () => pruneContainers())
  );
}

function confirmRemoveSelectedContainers() {
  const count = selectedContainerIds.value.length;
  if (count === 0) return;
  const ids = [...selectedContainerIds.value];
  openModal(
    `Remove ${count} Containers`,
    "Remove selected containers? This cannot be undone.",
    () =>
      scheduleDestructive(`Removing ${count} containers`, async () => {
        await runAction(async () => {
          await runBatch(ids, removeContainerCore);
          await loadContainers();
        });
        clearContainerSelection();
      }),
    "DELETE"
  );
}

function confirmRemoveSelectedImages() {
  const count = selectedImageIds.value.length;
  if (count === 0) return;
  const ids = [...selectedImageIds.value];
  openModal(
    `Remove ${count} Images`,
    "Remove selected images?",
    () =>
      scheduleDestructive(`Removing ${count} images`, async () => {
        await runAction(async () => {
          await runBatch(ids, removeImageCore);
          await loadImages();
        });
        clearImageSelection();
      }),
    "DELETE"
  );
}

function confirmRemoveSelectedVolumes() {
  const count = selectedVolumeNames.value.length;
  if (count === 0) return;
  const names = [...selectedVolumeNames.value];
  openModal(
    `Remove ${count} Volumes`,
    "Remove selected volumes?",
    () =>
      scheduleDestructive(`Removing ${count} volumes`, async () => {
        await runAction(async () => {
          await runBatch(names, removeVolumeCore);
          await loadVolumes();
        });
        clearVolumeSelection();
      }),
    "DELETE"
  );
}

async function startSelectedContainers() {
  if (!selectedContainerIds.value.length) return;
  await runAction(async () => {
    await runBatch(selectedContainerIds.value, startContainerCore);
    await loadContainers();
  });
}

async function stopSelectedContainers() {
  if (!selectedContainerIds.value.length) return;
  await runAction(async () => {
    await runBatch(selectedContainerIds.value, stopContainerCore);
    await loadContainers();
  });
}

async function restartSelectedContainers() {
  if (!selectedContainerIds.value.length) return;
  await runAction(async () => {
    await runBatch(selectedContainerIds.value, restartContainerCore);
    await loadContainers();
  });
}

function changeSort(kind, key) {
  if (kind === "container") {
    const next = toggleSort(containerSortKey.value, containerSortDir.value, key);
    containerSortKey.value = next.key;
    containerSortDir.value = next.dir;
    scheduleSavePrefs();
    return;
  }
  if (kind === "image") {
    const next = toggleSort(imageSortKey.value, imageSortDir.value, key);
    imageSortKey.value = next.key;
    imageSortDir.value = next.dir;
    scheduleSavePrefs();
    return;
  }
  if (kind === "volume") {
    const next = toggleSort(volumeSortKey.value, volumeSortDir.value, key);
    volumeSortKey.value = next.key;
    volumeSortDir.value = next.dir;
    scheduleSavePrefs();
  }
}

function sortIndicator(kind, key) {
  if (kind === "container" && containerSortKey.value === key) {
    return containerSortDir.value === "asc" ? "▲" : "▼";
  }
  if (kind === "image" && imageSortKey.value === key) {
    return imageSortDir.value === "asc" ? "▲" : "▼";
  }
  if (kind === "volume" && volumeSortKey.value === key) {
    return volumeSortDir.value === "asc" ? "▲" : "▼";
  }
  return "";
}

function toggleMenu(type, id) {
  if (menu.value.type === type && menu.value.id === id) {
    menu.value = { type: "", id: "" };
  } else {
    menu.value = { type, id };
  }
}

function isMenuOpen(type, id) {
  return menu.value.type === type && menu.value.id === id;
}

function closeMenu() {
  menu.value = { type: "", id: "" };
}

function statusClass(status) {
  const value = String(status || "").toLowerCase();
  if (value.includes("up")) return "up";
  if (value.includes("exited") || value.includes("dead")) return "down";
  return "idle";
}

function pushToast(message, actionLabel, onAction, duration = 4000) {
  const id = ++toastSeq;
  const toast = { id, message, actionLabel, onAction };
  toasts.value = [...toasts.value, toast];
  if (!actionLabel) {
    setTimeout(() => removeToast(id), duration);
  }
  return id;
}

function removeToast(id) {
  toasts.value = toasts.value.filter((t) => t.id !== id);
}

function scheduleDestructive(message, action) {
  const delay = 4000;
  const id = pushToast(`${message} (undo in ${delay / 1000}s)`, "Undo", () => {
    clearTimeout(timer);
    removeToast(id);
    pushToast("Cancelled", null, null, 2000);
  });
  const timer = setTimeout(async () => {
    removeToast(id);
    await runAction(action);
    pushToast("Completed", null, null, 2000);
  }, delay);
}

function applyUiSettings(prefs) {
  containerSortKey.value = prefs.containerSortKey || containerSortKey.value;
  containerSortDir.value = prefs.containerSortDir || containerSortDir.value;
  imageSortKey.value = prefs.imageSortKey || imageSortKey.value;
  imageSortDir.value = prefs.imageSortDir || imageSortDir.value;
  volumeSortKey.value = prefs.volumeSortKey || volumeSortKey.value;
  volumeSortDir.value = prefs.volumeSortDir || volumeSortDir.value;
  containerFilter.value = prefs.containerFilter || containerFilter.value;
}

function scheduleSavePrefs() {
  clearTimeout(prefsSaveTimer);
  prefsSaveTimer = setTimeout(async () => {
    settings.value.containerSortKey = containerSortKey.value;
    settings.value.containerSortDir = containerSortDir.value;
    settings.value.imageSortKey = imageSortKey.value;
    settings.value.imageSortDir = imageSortDir.value;
    settings.value.volumeSortKey = volumeSortKey.value;
    settings.value.volumeSortDir = volumeSortDir.value;
    settings.value.containerFilter = containerFilter.value;
    await call("app.SettingsService.Update", settings.value);
  }, 300);
}

async function loadSettings() {
  settings.value = await call("app.SettingsService.Get");
  applyUiSettings(settings.value);
}

async function saveSettings() {
  await call("app.SettingsService.Update", settings.value);
  selectedEngine.value = settings.value.preferredEngine || "";
  if (selectedEngine.value) {
    await call("app.EngineService.SelectEngine", selectedEngine.value);
  }
}

async function toggleAutoStart() {
  try {
    settings.value = await call("app.SettingsService.SetAutoStart", settings.value.autoStart);
  } catch (err) {
    error.value = err?.message ?? String(err);
    settings.value.autoStart = !settings.value.autoStart;
  }
}

onMounted(async () => {
  Events.setup();
  setupTerminal();
  Events.On("ui:open-settings", () => {
    active.value = "Settings";
    refreshActive();
  });
  Events.On("exec:output", (payload) => {
    if (!payload || payload.id !== execSessionId.value || !term) {
      return;
    }
    term.write(payload.data);
  });
  Events.On("exec:closed", (payload) => {
    if (!payload || payload.id !== execSessionId.value || !term) {
      return;
    }
    term.writeln("\\r\\n[session closed]");
    execSessionId.value = \"\";
  });
  await loadSettings();
  await refreshActive();
});

watch(active, () => {
  if (active.value === "Exec") {
    ensureTerminal();
  }
  refreshActive();
});

watch(containerFilter, () => {
  scheduleSavePrefs();
});

function setupTerminal() {
  if (term || !terminalEl.value) {
    return;
  }
  term = new Terminal({
    fontFamily: \"IBM Plex Mono, Menlo, monospace\",
    fontSize: 12,
    theme: { background: \"#0f1b2a\" }
  });
  fitAddon = new FitAddon();
  term.loadAddon(fitAddon);
  term.open(terminalEl.value);
  fitAddon.fit();
  term.onData((data) => {
    if (execSessionId.value) {
      call(\"app.EngineService.WriteExecSession\", execSessionId.value, data);
    }
  });
  window.addEventListener(\"resize\", () => {
    if (!fitAddon) return;
    fitAddon.fit();
    resizeExecSession();
  });
}

async function ensureTerminal() {
  await nextTick();
  if (!term) {
    setupTerminal();
  }
}
</script>
const confirmInput = ref("");
const confirmRequired = ref("");
