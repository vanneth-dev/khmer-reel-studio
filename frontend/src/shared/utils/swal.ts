import Swal from "sweetalert2";

export const studioSwal = Swal.mixin({
  buttonsStyling: false,
  customClass: {
    popup: "studio-swal-popup khmer-safe",
    title: "studio-swal-title khmer-safe",
    htmlContainer: "studio-swal-html khmer-safe",
    actions: "studio-swal-actions",
    confirmButton: "studio-swal-btn studio-swal-btn-primary khmer-safe",
    cancelButton: "studio-swal-btn studio-swal-btn-cancel khmer-safe",
  },
});

export interface ConfirmDangerOptions {
  title: string;
  text: string;
  confirmText?: string;
  cancelText?: string;
}

export async function confirmDangerAction(
  opts: ConfirmDangerOptions,
): Promise<boolean> {
  const result = await studioSwal.fire({
    icon: "warning",
    title: opts.title,
    text: opts.text,
    showCancelButton: true,
    confirmButtonText: opts.confirmText ?? "Delete",
    cancelButtonText: opts.cancelText ?? "Cancel",
    reverseButtons: true,
    focusCancel: true,
    customClass: {
      popup: "studio-swal-popup khmer-safe",
      title: "studio-swal-title khmer-safe",
      htmlContainer: "studio-swal-html khmer-safe",
      actions: "studio-swal-actions",
      confirmButton: "studio-swal-btn studio-swal-btn-danger khmer-safe",
      cancelButton: "studio-swal-btn studio-swal-btn-cancel khmer-safe",
    },
  });
  return result.isConfirmed;
}

export async function showErrorAlert(title: string, text: string): Promise<void> {
  await studioSwal.fire({
    icon: "error",
    title,
    text,
    confirmButtonText: "OK",
  });
}

export async function showSuccessToast(title: string): Promise<void> {
  await studioSwal.fire({
    toast: true,
    position: "top-end",
    icon: "success",
    title,
    showConfirmButton: false,
    timer: 2600,
    timerProgressBar: true,
    customClass: {
      popup: "studio-swal-toast studio-swal-toast-success khmer-safe",
      title: "khmer-safe",
    },
  });
}
