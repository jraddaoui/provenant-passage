import { expect, it, vi } from "vitest";

import { createUploader } from "@/upload";

function mockUploadResponse(status: number, responseText: string) {
  vi.spyOn(XMLHttpRequest.prototype, "send").mockImplementation(function (
    this: XMLHttpRequest,
  ) {
    Object.defineProperties(this, {
      status: { value: status },
      responseText: { value: responseText },
    });
    queueMicrotask(() => this.dispatchEvent(new ProgressEvent("load")));
  });
}

it("passes the accepted AIP UUID to the caller after upload", async () => {
  const uuid = "5f23dba4-d259-4437-89eb-a133bd38af5f";
  mockUploadResponse(202, JSON.stringify({ uuid }));
  const accepted = vi.fn();
  const { uppy } = createUploader(
    () => "files_and_metadata",
    () => {},
    accepted,
  );
  try {
    uppy.addFile({
      name: "a.tar",
      type: "application/x-tar",
      data: new Blob(["bytes"]),
    });
    const result = await uppy.upload();
    expect(result?.successful).toHaveLength(1);
    expect(accepted).toHaveBeenCalledExactlyOnceWith(uuid);
  } finally {
    uppy.destroy();
  }
});

it.each([
  [202, "{}"],
  [202, '{"uuid":""}'],
  [202, '{"uuid":123}'],
  [202, "invalid JSON"],
  [200, '{"uuid":"unexpected-status"}'],
  [500, '{"message":"Upload failed"}'],
])(
  "does not redirect for an unusable upload response (%s, %s)",
  async (status, body) => {
    mockUploadResponse(status, body);
    const accepted = vi.fn();
    const { uppy } = createUploader(
      () => "files_and_metadata",
      () => {},
      accepted,
    );
    try {
      uppy.addFile({
        name: "a.tar",
        type: "application/x-tar",
        data: new Blob(["bytes"]),
      });
      const result = await uppy.upload();
      expect(result?.failed).toHaveLength(1);
      expect(accepted).not.toHaveBeenCalled();
    } finally {
      uppy.destroy();
    }
  },
);

it("freezes the selected profile for retries and unlocks only after removal", () => {
  let selection = "files_and_metadata" as
    "files_and_metadata" | "original_and_extracted";
  const lock = vi.fn();
  const { uppy, endpoint } = createUploader(
    () => selection,
    lock,
    () => {},
  );
  const id = uppy.addFile({
    name: "a.tar",
    type: "application/x-tar",
    data: new Blob(["bytes"]),
  });
  selection = "original_and_extracted";
  uppy.opts.onBeforeUpload?.(uppy.getState().files);
  expect(endpoint()).toContain("profile=original_and_extracted");
  selection = "files_and_metadata";
  expect(endpoint()).toContain("profile=original_and_extracted");
  uppy.opts.onBeforeUpload?.(uppy.getState().files);
  expect(endpoint()).toContain("profile=original_and_extracted");
  uppy.removeFile(id);
  expect(lock).toHaveBeenLastCalledWith(false);
  uppy.destroy();
});
