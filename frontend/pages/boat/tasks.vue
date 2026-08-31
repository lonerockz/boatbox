<template>
  <BaseContainer class="pb-16">
    <BaseSectionHeader class="mb-4">
      {{ $t("boat.tasks.title") }}
      <template #description>{{ $t("boat.tasks.description") }}</template>
    </BaseSectionHeader>

    <!-- Filters and the primary action. Kept on one row at phone width so the
         list itself stays above the fold. -->
    <div class="mb-4 flex flex-wrap items-center gap-2">
      <ButtonGroup>
        <Button :variant="showOpenOnly ? 'default' : 'outline'" size="sm" @click="showOpenOnly = true">
          {{ $t("boat.tasks.filter_open") }}
        </Button>
        <Button :variant="showOpenOnly ? 'outline' : 'default'" size="sm" @click="showOpenOnly = false">
          {{ $t("boat.tasks.filter_all") }}
        </Button>
      </ButtonGroup>

      <Button :variant="mineOnly ? 'default' : 'outline'" size="sm" @click="mineOnly = !mineOnly">
        {{ $t("boat.tasks.filter_mine") }}
      </Button>

      <Button class="ml-auto" size="sm" @click="openCreate">
        <MdiPlus class="mr-1 size-4" />
        {{ $t("boat.tasks.new") }}
      </Button>
    </div>

    <div v-if="pending" class="space-y-2">
      <Skeleton v-for="i in 3" :key="i" class="h-24 w-full" />
    </div>

    <div v-else-if="visibleTasks.length === 0" class="rounded-lg border border-dashed p-8 text-center">
      <p class="text-muted-foreground">
        {{ showOpenOnly ? $t("boat.tasks.empty_open") : $t("boat.tasks.empty_all") }}
      </p>
    </div>

    <div v-else class="space-y-2">
      <template v-for="task in topLevel" :key="task.id">
        <BoatTaskCard
          :task="task"
          :assignee-name="crewName(task.assignedUserId)"
          :qualification-name="qualificationName(task.requiredQualificationId)"
        />
        <!-- Children sit indented under their parent so a big job reads as one
             thing rather than scattered rows. -->
        <div v-if="childrenOf(task.id).length" class="ml-4 space-y-2 border-l pl-3">
          <BoatTaskCard
            v-for="child in childrenOf(task.id)"
            :key="child.id"
            :task="child"
            :assignee-name="crewName(child.assignedUserId)"
            :qualification-name="qualificationName(child.requiredQualificationId)"
          />
        </div>
      </template>
    </div>

    <BoatTaskFormDialog :crew="crewList" :qualifications="qualificationList" @saved="refresh()" />
  </BaseContainer>
</template>

<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import MdiPlus from "~icons/mdi/plus";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Button, ButtonGroup } from "@/components/ui/button";
  import { Skeleton } from "@/components/ui/skeleton";
  import BoatTaskCard from "@/components/Boat/TaskCard.vue";
  import BoatTaskFormDialog from "@/components/Boat/TaskFormDialog.vue";
  import { DialogID } from "@/components/ui/dialog-provider/utils";
  import { useDialog } from "@/components/ui/dialog-provider";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();
  useHead({ title: "Boatbox | " + t("boat.tasks.title") });

  const api = useUserApi();

  const { openDialog } = useDialog();

  const showOpenOnly = ref(true);
  const mineOnly = ref(false);

  // Fetch everything once and filter client-side. A boat's task list is tens of
  // rows, not thousands, and filtering locally keeps the toggles instant when
  // the connection is a phone on a marina wifi.
  const {
    data: tasks,
    pending,
    refresh,
  } = useAsyncData("boat-tasks", async () => {
    const { data, error } = await api.boat.getTasks();
    return error ? [] : data;
  });

  const { data: crew } = useAsyncData("boat-crew", async () => {
    const { data, error } = await api.group.getMembers();
    return error ? [] : data;
  });

  const { data: qualifications } = useAsyncData("boat-qualifications", async () => {
    const { data, error } = await api.boat.getQualifications();
    return error ? [] : data;
  });

  const selfId = ref("");
  onMounted(async () => {
    const { data, error } = await api.user.self();
    if (!error) selfId.value = data.item.id;
  });

  // Narrow the async refs once here so the template never has to deal with
  // undefined, which also keeps vue-tsc happy.
  const crewList = computed(() => crew.value ?? []);
  const qualificationList = computed(() => qualifications.value ?? []);

  const visibleTasks = computed(() => {
    let list = tasks.value ?? [];

    if (showOpenOnly.value) {
      list = list.filter(task => task.status !== "done" && task.status !== "cancelled");
    }
    if (mineOnly.value) {
      list = list.filter(task => task.assignedUserId === selfId.value);
    }
    return list;
  });

  // A child whose parent is filtered out still needs to appear, or work would
  // silently vanish from the list.
  const visibleIds = computed(() => new Set(visibleTasks.value.map(t => t.id)));

  const topLevel = computed(() =>
    visibleTasks.value.filter(t => !t.parentTaskId || !visibleIds.value.has(t.parentTaskId))
  );

  function childrenOf(id: string) {
    return visibleTasks.value.filter(t => t.parentTaskId === id);
  }

  function crewName(userId?: string): string | undefined {
    if (!userId) return undefined;
    return crewList.value.find(member => member.id === userId)?.name;
  }

  function qualificationName(id?: string): string | undefined {
    if (!id) return undefined;
    return qualificationList.value.find(q => q.id === id)?.name;
  }

  function openCreate() {
    openDialog(DialogID.BoatTaskForm);
  }
</script>
