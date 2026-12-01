<script setup lang="ts">
import "@uppy/core/css/style.css";
import "@uppy/dashboard/css/style.css";
import Dashboard from "@uppy/vue/dashboard";
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useRouter } from "vue-router";

import IconInfo from "~icons/akar-icons/info-fill";

import { useTheme } from "@/composables/useTheme";
import type { ProvenantAipProfileEnum } from "@/openapi-generator";
import { profiles } from "@/profiles";
import { createUploader } from "@/upload";

const selected = ref<ProvenantAipProfileEnum>("files_and_metadata");
const locked = ref(false);
const error = ref("");
const router = useRouter();
const { theme } = useTheme();
const { uppy } = createUploader(
  () => selected.value,
  (value) => {
    locked.value = value;
  },
  (uuid) => {
    void router.push(`/aips/${uuid}`);
  },
);
uppy.on("upload-error", (_file, cause) => {
  error.value = cause.message;
});
uppy.on("upload", () => {
  error.value = "";
});
const dashboardOptions = computed(() => ({
  theme: theme.value,
  width: "100%",
  height: 340,
  proudlyDisplayPoweredByUppy: false,
}));
watch(theme, (value) =>
  uppy.getPlugin("Dashboard")?.setOptions({ theme: value }),
);
onBeforeUnmount(() => uppy.destroy());
</script>
<template>
  <fieldset class="mb-3" :disabled="locked">
    <legend class="h4">What should the OCFL object retain?</legend>
    <p class="text-body-secondary">
      Choose which files from the original Archivematica AIP should be kept
      during conversion.
    </p>
    <label
      v-for="(profile, index) in profiles"
      :key="profile.value"
      class="profile-option border rounded p-3 mb-2 d-flex gap-3"
      :class="{ selected: selected === profile.value }"
    >
      <input
        v-model="selected"
        class="form-check-input flex-shrink-0"
        type="radio"
        name="profile"
        :value="profile.value"
        :aria-describedby="profile.value + '-help'"
      />
      <span
        ><span class="fw-semibold">{{ index + 1 }}. {{ profile.label }}</span
        ><span
          v-if="index === 0"
          class="badge bg-primary-subtle text-primary-emphasis ms-2"
          >Default</span
        ><span
          :id="profile.value + '-help'"
          class="d-block small text-body-secondary mt-1"
          >{{ profile.help }}</span
        ></span
      >
    </label>
  </fieldset>
  <details class="mb-4 rounded border p-3">
    <summary class="fw-semibold">
      What's the difference and which should I choose?
      <IconInfo class="info-icon fs-6 ms-2" aria-hidden="true" />
    </summary>
    <div class="small mt-3">
      <p>
        By default, Archivematica AIPs are stored in Bags (<a
          href="https://www.rfc-editor.org/info/rfc8493/"
          target="_blank"
          rel="noopener noreferrer"
          >RFC 8493</a
        >), a specification that includes some additional packaging files. These
        upload options allow you to decide whether or not to retain any of the
        original bag's packaging files for historical purposes.
      </p>
      <p>
        Bag packaging files include: a bag declaration (<code>bagit.txt</code>),
        a metadata file (<code>bag-info.txt</code>), a payload manifest with
        object checksums, and a tag-manifest with checksums of the other
        packaging files.
      </p>
      <ul class="mb-0">
        <li class="mb-3">
          <strong>Objects and metadata only</strong> is the default and should
          work for most use cases. Unless you have a specific reason to keep bag
          packaging files, choose this option. Note that if your original
          transfer was a bag, Archivematica already keeps the bag packaging
          files as logs, and Provenant will not remove these logs during
          conversion.
        </li>
        <li class="mb-3">
          <strong>Objects, metadata, and checksum files</strong> will allow you
          or a future caretaker to compare the OCFL manifest file with the bag's
          original payload manifests (i.e. <code>manifest.txt</code> and
          <code>tag-manifest.txt</code>). Choose this option if you want an
          additional method to confirm integrity and authenticity across the
          conversion process.
        </li>
        <li>
          <strong>Original AIP plus objects and metadata</strong> will keep the
          entire original AIP as version 1 of the OCFL object, with extracted
          files and metadata added to a v2 directory. The resulting package will
          be much larger, but this option allows you to roll back to the
          original Archivematica AIP at any point in the future. Choose this
          option if storage space is not a concern and you want the most
          flexibility and auditability.
        </li>
      </ul>
    </div>
  </details>
  <p>
    Choose one Archivematica AIP in <strong>.tar or .7z</strong> format. Import
    starts after upload.
  </p>
  <p v-if="locked" class="small text-body-secondary">
    Output contents are fixed for this upload and its retries. Remove the file
    to change the selection.
  </p>
  <div v-if="error" class="alert alert-danger" role="alert">
    {{ error }} <RouterLink to="/aips">Check the AIPs list</RouterLink> before
    retrying if the response was interrupted.
  </div>
  <Dashboard :uppy="uppy" :props="dashboardOptions" />
</template>
<style scoped>
.info-icon {
  color: var(--bs-link-color);
}
.profile-option {
  cursor: pointer;
}
.profile-option.selected {
  border-color: var(--bs-primary) !important;
  background: var(--bs-primary-bg-subtle);
}
:deep(.uppy-Root),
:deep(.uppy-u-reset) {
  font-family: var(--bs-body-font-family);
}
:deep(.uppy-Dashboard-inner) {
  border-radius: var(--bs-border-radius);
  border-color: var(--bs-border-color);
  background: var(--bs-tertiary-bg);
}
</style>
