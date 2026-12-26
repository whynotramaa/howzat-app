type Text = { title: string; parts: [string, string][] };

export const privacyText: Text = {
  title: "Privacy policy",
  parts: [
    [
      "What we keep",
      "Your name, date of birth, email, playing role, attendance, match scores, fees, coach notes and report cards. For players under 18 we also keep a guardian's name and email and a record of their approval.",
    ],
    [
      "Who can see it",
      "Your coaches see the players in their own batches. The head coach sees their own academy. There is no public search for people. Public match pages show players under 18 by first name and last initial only.",
    ],
    [
      "Voice notes",
      "Coaches record short clips about training. They are turned into text on our own server and are never sent to another company for this. Clips are deleted after 180 days unless your academy chooses sooner. The text stays.",
    ],
    [
      "Players under 18",
      "A parent or guardian must approve before an account can be used. They can withdraw that approval at any time with the same link.",
    ],
    [
      "Services we use",
      "[List the hosting, email and sign-in providers in use, and where they keep data]",
    ],
    [
      "Your choices",
      "You can download your data and delete your account in Settings. Deleting takes 14 days, so you can change your mind.",
    ],
    ["Contact", "[Add a named contact for privacy questions and complaints]"],
  ],
};

export const termsText: Text = {
  title: "Terms",
  parts: [
    ["Using Howzat", "[Describe who may use the service and on what basis]"],
    [
      "Academies",
      "An academy is responsible for the people it adds, for having permission to add them, and for what its coaches record.",
    ],
    [
      "Fees",
      "Howzat records fees that academies tell us about. It does not take payments and is not a party to them.",
    ],
    [
      "Fair use",
      "Don't use Howzat to harass anyone, to record people without permission, or to upload material that isn't yours.",
    ],
    ["Liability", "[A lawyer must write this section]"],
    ["Law that applies", "[Add the country or state]"],
  ],
};
