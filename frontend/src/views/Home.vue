<script setup>
import Button from "@/components/ui/Button.vue";
import Card from "@/components/ui/Card.vue";
import HomeMetricsCard from "@/components/HomeMetricsCard.vue";
import CursorAccountCard from "@/components/CursorAccountCard.vue";
import { useMessage } from "@/composables/useMessage";
import { openAdExternalURL } from "@/services/clientApi";
import {
  appState,
  appViewState,
  openConfigWindow,
  openModelConfigWindow,
  syncHomeMetrics,
  syncServiceState,
  toUserError,
  toggleService,
} from "@/state/appState";
import { Events } from "@wailsio/runtime";
import { onBeforeUnmount, onMounted } from "vue";

const DEEPLINK_IMPORTED_EVENT = "deeplink:imported";
const message = useMessage();
let unsubscribeDeeplinkImported = null;

const homeAds = [
  {
    id: "xiaoha-console",
    title: "小哈 AI",
    subtitle: "xiaohaweb.com · 打开控制台",
    url: "https://xiaohaweb.com",
  },
  {
    id: "xiaoha-github",
    title: "GitHub 下载",
    subtitle: "github.com/xiaoha-6/cursor-",
    url: "https://github.com/xiaoha-6/cursor-/releases",
  },
  {
    id: "xiaoha-qq",
    title: "QQ 交流群",
    subtitle: "863407368",
    url: "https://qm.qq.com/cgi-bin/qm/qr?jump_from=webapi&group_code=863407368",
  },
];

function asString(value) {
  if (typeof value === "string") {
    return value.trim();
  }
  if (typeof value === "number" || typeof value === "boolean") {
    return String(value);
  }
  return "";
}

function asBoolean(value) {
  return value === true || value === "true" || value === 1 || value === "1";
}

function showActionError(title, error) {
  const detail = String(error || "服务错误").trim() || "服务错误";
  message(`${title}：${detail}`);
}

async function handleOpenHomeAd(slotId) {
  const ad = homeAds.find((item) => item.id === asString(slotId));
  if (!ad?.url) {
    return;
  }
  try {
    await openAdExternalURL(ad.url);
  } catch (error) {
    showActionError("打开中转站失败", error);
  }
}

async function handleToggleService() {
  const result = await toggleService();
  if (!result.ok) {
    showActionError("服务操作失败", result.error);
  }
}

async function handleRefreshState() {
  const [serviceStateResult] = await Promise.allSettled([
    syncServiceState(),
    syncHomeMetrics(),
  ]);
  if (serviceStateResult.status === "rejected") {
    showActionError("刷新失败", toUserError(serviceStateResult.reason));
  }
}

async function handleRefreshMetrics() {
  const result = await syncHomeMetrics();
  if (result.ok) {
    message("刷新成功");
    return;
  }
  showActionError("刷新失败", result.error);
}

async function handleOpenConfig() {
  try {
    await openConfigWindow();
  } catch (error) {
    showActionError("打开失败", toUserError(error));
  }
}

async function handleOpenModelConfig() {
  try {
    await openModelConfigWindow();
  } catch (error) {
    showActionError("打开失败", toUserError(error));
  }
}

function handleDeeplinkImported(event) {
  const data = event?.data && typeof event.data === "object" ? event.data : {};
  const name = asString(data.displayName) || "小哈AI";
  const updated = asBoolean(data.updated);
  message(updated ? `已更新「${name}」模型配置` : `已导入「${name}」模型配置`);
}

onMounted(() => {
  unsubscribeDeeplinkImported = Events.On(DEEPLINK_IMPORTED_EVENT, handleDeeplinkImported);
});

onBeforeUnmount(() => {
  if (unsubscribeDeeplinkImported) {
    unsubscribeDeeplinkImported();
  }
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-y-auto scroll-shadow-bottom p-4 pt-0 text-[#e5e5e5]">
    <HomeMetricsCard
      :metrics="appState.homeMetrics"
      :loading="appState.homeMetricsLoading"
      :error="appState.homeMetricsError"
      :home-ads="homeAds"
      @refresh="handleRefreshMetrics"
      @open-ad="handleOpenHomeAd"
    />

    <Card>
      <div class="flex flex-col gap-4">
        <div class="center-row justify-between gap-4">
          <div class="flex flex-col gap-1">
            <div class="text-sm" :class="appViewState.serviceStatusClass">
              {{ appViewState.serviceStatusText }}
            </div>
          </div>
          <div class="center-row gap-2">
            <Button variant="primary" :disabled="appState.serviceBusy" @click="handleToggleService">
              <span class="icon-[mdi--pause] text-[16px]" v-if="appState.serviceRunning"></span>
              <span class="icon-[mdi--play] text-[16px]" v-else></span>
              <span> {{ appViewState.serviceButtonText }}</span>
            </Button>
          </div>
        </div>

        <div v-if="appState.serviceLastError"
          class="rounded-[8px] border border-[#4b1d1d] bg-[#2a1313] px-3 py-2 text-sm text-[#fca5a5]">
          {{ appState.serviceLastError }}
        </div>
      </div>
    </Card>

    <CursorAccountCard />

    <Card class="">
      <div class="flex items-center justify-between gap-4">
        <div>
          <h2 class="text-base font-medium text-white">本地配置</h2>
          <div class="text-sm text-[#a3a3a3]">打开设置目录，或单独管理模型配置</div>
        </div>
        <div class="center-row gap-2">
          <Button variant="default" @click="handleOpenConfig">设置文件夹</Button>
          <Button variant="primary" @click="handleOpenModelConfig">模型配置</Button>
        </div>
      </div>
    </Card>
  </div>
</template>
