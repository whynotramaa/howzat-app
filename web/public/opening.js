if (
  !sessionStorage.getItem("howzat-opened") &&
  !/^\/(m|t|a|matches\/[^/]+\/take)\//.test(location.pathname)
)
  document.documentElement.dataset.opening = "";
sessionStorage.setItem("howzat-opened", "1");
