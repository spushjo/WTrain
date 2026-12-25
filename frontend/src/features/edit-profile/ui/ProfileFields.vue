<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { FormField, SegmentedControl } from "@/shared/ui";
import TimeZoneSelect from "./TimeZoneSelect.vue";

const timeZone = defineModel<string>("timeZone", { required: true });
const unitSystem = defineModel<string>("unitSystem", { required: true });
const { t } = useI18n();
const units = computed(() => [
  { value: "metric", label: t("setup.units_metric") },
  { value: "imperial", label: t("setup.units_imperial") },
]);
</script>

<template>
  <div class="profile-fields">
    <FormField
      v-slot="{ id, describedBy }"
      :label="t('profile.time_zone')"
      :hint="t('setup.time_zone_help')"
    >
      <TimeZoneSelect :id="id" v-model="timeZone" :described-by="describedBy" />
    </FormField>
    <SegmentedControl
      v-model="unitSystem"
      :legend="t('profile.units')"
      :options="units"
    />
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.profile-fields {
  @apply flex flex-col gap-5;
}
</style>
