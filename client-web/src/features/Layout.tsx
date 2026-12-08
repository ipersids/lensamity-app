import { Outlet, useLocation } from "react-router";
import ErrorBoundary from "./ErrorBoundary";
import Footer from "./Footer";
import Header from "./Header";

const Layout = () => {
  const location = useLocation();

  return (
    <section className="layout">
      <Header />
      <main>
        <ErrorBoundary resetKey={location.key}>
          <Outlet />
        </ErrorBoundary>
      </main>
      <Footer />
    </section>
  );
};

export default Layout;
