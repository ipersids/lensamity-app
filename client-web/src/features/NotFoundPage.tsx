import { QuestionMarkCircleIcon } from "@heroicons/react/24/outline";
import { Link } from "react-router";

const NotFoundPage = () => (
  <div className="not-found-page">
    <span className="not-found-page-icon" aria-hidden="true">
      <QuestionMarkCircleIcon />
    </span>
    <h1>Page not found</h1>
    <p>The link may be broken, or the page may have been removed.</p>
    <Link to="/">Go to home page</Link>
  </div>
);

export default NotFoundPage;
