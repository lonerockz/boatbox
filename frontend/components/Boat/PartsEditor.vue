<template>
  <div class="flex flex-col gap-2">
    <Label v-if="label">{{ label }}</Label>

    <ul v-if="rows.length" class="flex flex-col gap-2">
      <li v-for="(row, i) in rows" :key="i" class="flex items-center gap-2">
        <span class="min-w-0 flex-1 truncate text-sm">{{ row.name || $t("boat.parts.unknown_part") }}</span>
        <Input
          v-model.number="row.quantity"
          type="number"
          step="any"
          class="w-20 shrink-0"
          :aria-label="$t('boat.parts.quantity')"
          @input="emitChange"
        />
        <Button type="button" variant="ghost" size="icon" class="size-8 shrink-0" @click="removeAt(i)">
          <MdiClose class="size-4" />
        </Button>
      </li>
    </ul>
    <p v-else class="text-sm text-muted-foreground">{{ emptyText }}</p>

    <!-- Adding a part searches the inventory rather than free text: a part that
         is not in stores cannot be drawn down, so it has to be a real item. -->
    <div class="flex items-center gap-2">
      <Input
        v-model="search"
        :placeholder="$t('boat.parts.search_placeholder')"
        class="flex-1"
        @input="onSearch"
        @keydown.enter.prevent
      />
    </div>
    <ul v-if="results.length" class="max-h-40 overflow-y-auto rounded-md border">
      <li v-for="item in results" :key="item.id">
        <button
          type="button"
          class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-accent"
          @click="add(item)"
        >
          <span class="truncate">{{ item.name }}</span>
          <span class="shrink-0 text-xs text-muted-foreground">
            {{ $t("boat.parts.aboard", { n: item.quantity }) }}
          </span>
        </button>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
  import MdiClose from "~icons/mdi/close";
  import { Button } from "@/components/ui/button";
  import { Input } from "@/components/ui/input";
  import { Label } from "@/components/ui/label";

  export type PartRow = { entityId: string; name: string; quantity: number };

  const props = withDefaults(
    defineProps<{
      modelValue: PartRow[];
      label?: string;
      emptyText?: string;
    }>(),
    { label: "", emptyText: "" }
  );

  const emit = defineEmits<{ "update:modelValue": [value: PartRow[]] }>();

  const api = useUserApi();

  const rows = ref<PartRow[]>([...props.modelValue]);
  const search = ref("");
  const results = ref<{ id: string; name: string; quantity: number }[]>([]);

  // Keep in step when the parent swaps the list out entirely, e.g. the
  // completion dialog pre-filling from the task's requirements.
  watch(
    () => props.modelValue,
    next => {
      rows.value = [...next];
    }
  );

  let searchTimer: ReturnType<typeof setTimeout> | undefined;
  function onSearch() {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(runSearch, 250);
  }

  async function runSearch() {
    const q = search.value.trim();
    if (q.length < 2) {
      results.value = [];
      return;
    }

    const { data, error } = await api.items.getAll({ q });
    if (error) {
      results.value = [];
      return;
    }

    const items = Array.isArray(data) ? data : (data?.items ?? []);
    const already = new Set(rows.value.map(r => r.entityId));
    results.value = items
      .filter((i: { id: string }) => !already.has(i.id))
      .slice(0, 8)
      .map((i: { id: string; name: string; quantity?: number }) => ({
        id: i.id,
        name: i.name,
        quantity: i.quantity ?? 0,
      }));
  }

  function add(item: { id: string; name: string }) {
    rows.value.push({ entityId: item.id, name: item.name, quantity: 1 });
    search.value = "";
    results.value = [];
    emitChange();
  }

  function removeAt(i: number) {
    rows.value.splice(i, 1);
    emitChange();
  }

  function emitChange() {
    emit("update:modelValue", [...rows.value]);
  }
</script>
