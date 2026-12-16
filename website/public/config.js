// Settings for the Aurora website. Nothing in this file is secret.
//
// To start selling: create three Payment Links in your Stripe dashboard
// (Products -> Aurora Pass -> Create payment link) and paste each link's
// address between the quotes below. While a line is empty, its button on the
// pricing page collects e-mail addresses for the waiting list instead.
window.AURORA = {
  stripe: {
    monthly: "",   // $2.99 every month
    yearly: "",    // $24.99 every year
    lifetime: ""   // $79.99 once
  },
  prices: { monthly: "2.99", yearly: "24.99", lifetime: "79.99" },
  repo: "johnny4091-allstar/Aurora-Media-server"
};
