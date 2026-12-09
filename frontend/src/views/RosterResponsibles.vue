<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { useToast } from 'openvue/usetoast';
import { OiChevronRight, OiExclamationTriangle } from '@openvue/openicons-vue';
import type { Roster } from '@gewis/grooster-backend-ts';
import PageHeader from '@/components/common/PageHeader.vue';
import { useRosterStore } from '@/stores/roster.store';
import { isoWeek, parseRosterDate } from '@/helpers/date';
import ApiService from '@/services/ApiService';

const route = useRoute();
const rosterStore = useRosterStore();
const toast = useToast();

const organId = computed(() => parseInt(route.params.id as string));
const loaded = ref(false);

/** User id -> per-organ nickname, falling back to the full name */
const memberNames = ref(new Map<number, string>());

function startOfToday() {
    const today = new Date();
    today.setHours(0, 0, 0, 0);
    return today;
}

// TODO Bring this filtering to backend instead of frontend
const rosters = computed(() => {
    const today = startOfToday();
    return Object.values(rosterStore.rosters)
        .filter((r) => r.organId === organId.value)
        .filter((r) => (parseRosterDate(r.date) ?? today) >= today)
        .sort((a, b) => (a.date ?? '').localeCompare(b.date ?? '') || (a.name ?? '').localeCompare(b.name ?? ''));
});

const rows = computed(() =>
    rosters.value.map((roster) => {
        const date = parseRosterDate(roster.date);
        return {
            roster,
            date,
            responsibles: rosterStore
                .getResponsibles(roster.id)
                .map((r) => ({ id: r.userId, name: memberNames.value.get(r.userId) }))
                .filter((r): r is { id: number; name: string } => !!r.name)
                .sort((a, b) => a.name.localeCompare(b.name)),
        };
    }),
);

async function loadMembers() {
    const [userResponse, settingsResponse] = await Promise.all([
        ApiService.user.getUsers(organId.value),
        ApiService.organ.getMembersSettings(organId.value),
    ]);
    const nicknames = new Map(settingsResponse.data.map((setting) => [setting.userId, setting.username]));
    memberNames.value = new Map(userResponse.data.map((user) => [user.id, nicknames.get(user.id) || user.name]));
}

async function load() {
    loaded.value = false;
    try {
        // Rosters first, so the store can clear responsibles of rosters that no longer have any
        const rostersAndResponsibles = rosterStore
            .fetchRosters(organId.value)
            .then(() => rosterStore.fetchOrganResponsibles(organId.value));
        await Promise.all([rostersAndResponsibles, loadMembers()]);
    } catch (error) {
        console.error('Failed to load responsibles overview:', error);
        toast.add({
            severity: 'error',
            summary: 'Failed to load responsibles',
            detail: 'Please reload the page to try again.',
            life: 5000,
        });
    }
    loaded.value = true;
}
watch(organId, load, { immediate: true });

const day = (date: Date) => date.toLocaleDateString('en-GB', { day: 'numeric' });
const month = (date: Date) => date.toLocaleDateString('en-GB', { month: 'short' });
const weekday = (date: Date) => date.toLocaleDateString('en-GB', { weekday: 'long' });

function openRoster(roster: Roster) {
    rosterStore.setSelectedRoster(roster.id);
}
</script>

<template>
    <div class="flex flex-1 flex-col gap-5 px-4 py-6 md:px-10 md:pb-8 md:pt-7">
        <PageHeader title="Responsibles">
            <template #meta>
                <span>Who organises each upcoming roster.</span>
            </template>
        </PageHeader>

        <ul
            v-if="rows.length"
            class="overflow-hidden rounded-card border border-surface bg-surface-0 dark:bg-surface-900"
        >
            <li v-for="row in rows" :key="row.roster.id" class="border-t border-surface first:border-t-0">
                <RouterLink
                    class="flex items-center gap-4 px-4 py-3.5 hover:bg-surface-50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary md:px-5 dark:hover:bg-surface-800"
                    :to="{ name: 'rosters', params: { id: organId } }"
                    @click="openRoster(row.roster)"
                >
                    <div
                        aria-hidden="true"
                        class="flex size-12 shrink-0 flex-col items-center justify-center rounded-lg bg-surface-100 leading-none dark:bg-surface-800"
                    >
                        <template v-if="row.date">
                            <span class="text-lg font-semibold">{{ day(row.date) }}</span>
                            <span class="text-[11px] uppercase text-surface-600 dark:text-surface-200">
                                {{ month(row.date) }}
                            </span>
                        </template>
                        <span v-else class="text-sm text-surface-600 dark:text-surface-200">–</span>
                    </div>

                    <div class="flex min-w-0 grow flex-col gap-2 md:flex-row md:items-center md:gap-5">
                        <div class="flex min-w-0 flex-col gap-0.5 md:w-[260px] md:shrink-0">
                            <span class="truncate text-[15px] font-semibold">{{ row.roster.name }}</span>
                            <span class="text-[13px] text-surface-600 dark:text-surface-200">
                                <template v-if="row.date">
                                    {{ weekday(row.date) }} · Week {{ isoWeek(row.date) }}
                                </template>
                                <template v-else>No date</template>
                            </span>
                        </div>

                        <ul v-if="row.responsibles.length" aria-label="Responsibles" class="flex flex-wrap gap-1.5">
                            <li
                                v-for="responsible in row.responsibles"
                                :key="responsible.id"
                                class="inline-flex h-8 items-center rounded-full border border-surface px-3 text-sm font-medium"
                            >
                                {{ responsible.name }}
                            </li>
                        </ul>
                        <span
                            v-else
                            class="inline-flex items-center gap-1.5 text-sm text-orange-700 dark:text-orange-300"
                        >
                            <OiExclamationTriangle aria-hidden="true" :size="16" />
                            No responsibles yet
                        </span>
                    </div>

                    <OiChevronRight
                        aria-hidden="true"
                        class="shrink-0 text-surface-600 dark:text-surface-200"
                        :size="18"
                    />
                </RouterLink>
            </li>
        </ul>

        <div
            v-else-if="loaded"
            class="flex flex-col items-center gap-3 rounded-card border border-dashed border-surface-400 px-6 py-12 text-center dark:border-surface-500"
        >
            <p class="text-[15px] font-semibold">No upcoming rosters</p>
            <p class="text-sm text-surface-600 dark:text-surface-200">
                Responsibles show up here once an upcoming roster is created.
            </p>
        </div>
    </div>
</template>
