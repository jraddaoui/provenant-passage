import type { ProvenantAipProfileEnum } from "@/openapi-generator";

export const profiles: {
  value: ProvenantAipProfileEnum;
  label: string;
  help: string;
}[] = [
  {
    value: "files_and_metadata",
    label: "Objects and metadata only",
    help: "Keeps all files from the AIP's data directory and the AIP's METS file. All original bag packaging files are discarded.",
  },
  {
    value: "files_metadata_and_manifests",
    label: "Objects, metadata, and checksum files",
    help: "Keeps the same objects and metadata as option 1. Additionally, a copy of the AIP bag's checksum files are kept.",
  },
  {
    value: "original_and_extracted",
    label: "Original AIP plus objects and metadata",
    help: "Keeps the same objects and metadata as option 1. This option also keeps an unedited, compressed version of the AIP as v1, then extracts the objects and metadata to create v2. Uses more storage space but supports full rollback to the original package.",
  },
];
export const profileLabel = (value: ProvenantAipProfileEnum) =>
  profiles.find((p) => p.value === value)?.label ?? value;
