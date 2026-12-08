// AI-generated: inline error message for forms and dialogs.

type FormErrorProps = {
  id: string;
  message: string;
};

const FormError = ({ id, message }: FormErrorProps) => (
  <p className="dialog-field-note dialog-field-note-error" id={id} role="alert" hidden={!message}>
    {message}
  </p>
);

export default FormError;
