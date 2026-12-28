import Swal from "sweetalert2";

export interface ConfirmDangerOptions {
  title: string;
  text: string;
  confirmText?: string;
  cancelText?: string;
}

export async function confirmDangerAction(
  opts: ConfirmDangerOptions,
): Promise<boolean> {
  const result = await Swal.fire({
    icon: "warning",
    title: opts.title,
    text: opts.text,
    showCancelButton: true,
    confirmButtonText: opts.confirmText ?? "Delete",
    cancelButtonText: opts.cancelText ?? "Cancel",
    confirmButtonColor: "#DC2626",
    cancelButtonColor: "#64748B",
    reverseButtons: true,
    focusCancel: true,
    customClass: {
      popup: "khmer-safe",
      title: "khmer-safe",
      htmlContainer: "khmer-safe",
    },
  });
  return result.isConfirmed;
}

export async function showErrorAlert(title: string, text: string): Promise<void> {
  await Swal.fire({
    icon: "error",
    title,
    text,
    confirmButtonColor: "#4F46E5",
    customClass: {
      popup: "khmer-safe",
      title: "khmer-safe",
      htmlContainer: "khmer-safe",
    },
  });
}

export async function showSuccessToast(title: string): Promise<void> {
  await Swal.fire({
    toast: true,
    position: "top-end",
    icon: "success",
    title,
    showConfirmButton: false,
    timer: 2600,
    timerProgressBar: true,
    customClass: {
      popup: "khmer-safe",
      title: "khmer-safe",
    },
  });
}
