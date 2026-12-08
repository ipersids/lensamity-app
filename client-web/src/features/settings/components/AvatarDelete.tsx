import { TrashIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { Dialog } from "radix-ui";
import { useState } from "react";
import useDeleteAvatar from "../../../hooks/useDeleteAvatar";
import { getErrorMessage } from "../../../services/api";
import FormError from "../../FormError";

const AvatarDelete = () => {
  const [open, setOpen] = useState(false);
  const deleteAvatar = useDeleteAvatar();
  const error = deleteAvatar.isError ? getErrorMessage(deleteAvatar.error) : "";

  const handleOpenChange = (isOpen: boolean) => {
    if (deleteAvatar.isPending) return;
    setOpen(isOpen);

    if (!isOpen) {
      deleteAvatar.reset();
    }
  };

  const handleDelete = () => {
    if (deleteAvatar.isPending) return;
    deleteAvatar.mutate(undefined, { onSuccess: () => handleOpenChange(false) });
  };

  return (
    <Dialog.Root open={open} onOpenChange={handleOpenChange}>
      <Dialog.Trigger asChild>
        <button
          className="settings-avatar-button settings-avatar-delete-button"
          type="button"
          aria-label="Delete profile photo"
        >
          <TrashIcon aria-hidden="true" />
        </button>
      </Dialog.Trigger>

      <Dialog.Portal>
        <Dialog.Overlay className="dialog-overlay" />
        <Dialog.Content className="dialog-content">
          <Dialog.Title className="dialog-title">Delete profile photo?</Dialog.Title>
          <Dialog.Description className="dialog-description">
            Your current profile photo cannot be restored after deletion. Please be certain.
          </Dialog.Description>
          <FormError id="error-delete-avatar" message={error} />
          <div className="dialog-actions">
            <Dialog.Close asChild>
              <button
                className="dialog-cancel-button"
                type="button"
                disabled={deleteAvatar.isPending}
              >
                Cancel
              </button>
            </Dialog.Close>
            <button
              className="dialog-save-button dialog-delete-button"
              type="button"
              onClick={handleDelete}
              disabled={deleteAvatar.isPending}
            >
              {deleteAvatar.isPending && <span className="button-spinner" aria-hidden="true" />}
              {deleteAvatar.isPending ? "Deleting..." : "Yes, delete profile photo"}
            </button>
          </div>
          <Dialog.Close asChild>
            <button
              className="dialog-close-button"
              type="button"
              aria-label="Close"
              disabled={deleteAvatar.isPending}
            >
              <XMarkIcon />
            </button>
          </Dialog.Close>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};

export default AvatarDelete;
