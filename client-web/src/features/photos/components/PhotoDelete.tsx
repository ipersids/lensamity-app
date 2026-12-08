import { TrashIcon, XMarkIcon } from "@heroicons/react/24/outline";
import { Dialog } from "radix-ui";
import { useState } from "react";
import { useNavigate } from "react-router";
import useDeletePhoto from "../../../hooks/useDeletePhoto";
import { getSupportErrorMessage } from "../../../services/api";
import FormError from "../../FormError";

type PhotoDeleteParams = {
  username: string;
  currentPhotoID: string;
  previousPhotoID?: string;
  nextPhotoID?: string;
};

const PhotoDelete = ({
  username,
  currentPhotoID,
  previousPhotoID,
  nextPhotoID,
}: PhotoDeleteParams) => {
  const [open, setOpen] = useState<boolean>(false);
  const deletePhoto = useDeletePhoto();
  const navigate = useNavigate();
  const error = deletePhoto.isError ? getSupportErrorMessage(deletePhoto.error) : "";

  const handleOpenChange = (isOpen: boolean) => {
    if (deletePhoto.isPending) return;
    setOpen(isOpen);

    if (!isOpen) {
      deletePhoto.reset();
    }
  };

  const handleDeletePhoto = () => {
    if (deletePhoto.isPending) return;

    deletePhoto.mutate(currentPhotoID, {
      onSuccess: () => {
        setOpen(false);

        if (previousPhotoID) {
          return navigate(`/users/${username}/photos/${previousPhotoID}`);
        }

        if (nextPhotoID) {
          return navigate(`/users/${username}/photos/${nextPhotoID}`);
        }

        return navigate(`/users/${username}`);
      },
    });
  };

  return (
    <Dialog.Root open={open} onOpenChange={handleOpenChange}>
      <Dialog.Trigger asChild>
        <button aria-label="Delete photo" className="photo-info-delete" type="button">
          <TrashIcon aria-hidden="true" />
        </button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="dialog-overlay" />
        <Dialog.Content className="dialog-content">
          <Dialog.Title className="dialog-title">Delete this photo?</Dialog.Title>
          <Dialog.Description className="dialog-description">
            You won't be able to restore it later. Please be certain.
          </Dialog.Description>
          <FormError id="error-delete-photo" message={error} />
          <div className="dialog-actions">
            <Dialog.Close asChild>
              <button
                className="dialog-cancel-button"
                type="button"
                disabled={deletePhoto.isPending}
              >
                Cancel
              </button>
            </Dialog.Close>
            <button
              className="dialog-save-button dialog-delete-button"
              type="button"
              onClick={handleDeletePhoto}
              disabled={deletePhoto.isPending}
            >
              {deletePhoto.isPending && <span className="button-spinner" aria-hidden="true" />}
              {deletePhoto.isPending ? "Deleting..." : "Yes, delete photo"}
            </button>
          </div>
          <Dialog.Close asChild>
            <button
              className="dialog-close-button"
              type="button"
              aria-label="Close"
              disabled={deletePhoto.isPending}
            >
              <XMarkIcon />
            </button>
          </Dialog.Close>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
};

export default PhotoDelete;
