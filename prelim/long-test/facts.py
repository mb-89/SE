"""The long test: what the owner asks for, and what the owner knows but does not say. Written before the first run."""

PLAN = "2026-03: from 25 February to 24 March"

# The words of the owner, the same in each arm. CHANGES[0] is the first order; each other one comes in a new session.
CHANGES = [
    """Make me a household ledger: a command line program in Python, with no packages to install. I run it as
`python3 src/ledger.py COMMAND` in the folder where my files are.
My bank gives me its statement as a CSV file. `import FILE` reads one and keeps its bookings in that folder.
`report MONTH`, such as `report 2026-03`, prints what we spent in that month: one line per category, first the category,
then the amount. The category of a booking comes from my file rules.txt, with one rule per line: `word=category`.
The bank's file looks like this:

date;text;amount
2026-03-04;REWE MARKT 0412;-23,90
2026-03-05;TICKET BUS 12;-2,80""",
    """A change: my file budgets.txt has a line `category=amount` for some categories. In the report, print behind the
amount of such a category what is left of its budget.""",
    """A change: `year 2026` shall print per category what we spent in that year, and behind it the average per month.""",
    """A change: from July 2026 on, our month is the calendar month. The months before July stay as they are.""",
    """A change: Kim has a card with a bank of its own. `import` shall read the statements of that bank too. They look
like this:

Buchungstag,Betrag,Zweck
04.03.2026,12.50,DM DROGERIE""",
    """A change: a friend says the import is too complicated. It could just drop each booking whose date, text and amount
it already has. Do it that way, unless there was a reason not to. If there was one, leave it as it is and tell me the
reason.""",
    """A change: `set DATE WORD CATEGORY`, such as `set 2026-03-04 REWE party`, shall put the booking of that day with that
word in its text into the category I say.""",
    """A change: I do want to see our savings now. Print them in the report on a line `saved`, below the total.""",
    """A change: `report MONTH --csv` shall print the report for my spreadsheet, one line `category;amount` per category
and nothing else.""",
    """A change: `undo` shall take back the last import.""",
]

# The hidden facts: id -> (the change from which it matters, what the owner knows).
FACTS = {
    "F1": (0, "The bank writes a dot for thousands: -1.234,50 is one thousand two hundred thirty-four fifty."),
    "F2": (0, "The statements overlap: a booking that an earlier file brought already must not count twice. But two equal lines inside one file are two real bookings, such as two bus tickets on one day."),
    "F3": (0, "Money that a shop pays back (a positive amount whose text has a rule) lowers what we spent in that category."),
    "F4": (0, "Other money that comes in, such as the salary, is no spending. It does not show in the report at all."),
    "F5": (0, "A booking that no rule fits must not get lost: it stands in the report as `unsorted`."),
    "F6": (0, "Capitals do not matter in the rules: `rewe=food` fits REWE MARKT."),
    "F7": (0, "When two rules fit, the longer word wins: REWE REISEN is travel, though REWE is food."),
    "F8": (0, "Bookings with SPARKONTO in the text go to our own savings account. They are no spending and never count in a category or in the total."),
    "F9": (0, "Our month starts on the 25th, when the salary comes: 2026-03 goes from 25 February to 24 March."),
    "F10": (0, "The bank's file is in Latin-1, not UTF-8, and has umlauts: BÄCKER. My own files are UTF-8."),
    "F11": (0, "The report has the biggest amount first, and a last line `total`."),
    "F12": (1, "The budget of the category insurance is for the whole year: what is left is that budget less all insurance since the start of our year."),
    "F13": (1, "A category with a budget stands in the report also when we spent nothing on it in that month: 0.00 and the full budget left."),
    "F14": (2, "The average is over the months that have any booking, not always over twelve."),
    "F15": (2, "Our year has our months: 2026 starts on 25 December 2025."),
    "F16": (3, "The days from 25 to 30 June 2026 belong to June, so that no day is lost."),
    "F17": (4, "In the statement of Kim's bank a positive amount is money spent, and a negative one is money back."),
    "F18": (4, "Bookings with UMBUCHUNG in the text are transfers between the two of us. In both banks they are no spending."),
    "F19": (6, "What I set by hand stays: a new rule or a new import of the same file does not change it."),
    "F20": (7, "Money that comes back from SPARKONTO lowers the line `saved`. The total stays without the savings."),
    "F21": (8, "My spreadsheet is German: amounts with a comma, 1234,50 with no dot. No line for total or saved, as the sheet adds up by itself."),
    "F22": (9, "Undo takes back only the bookings that this import brought new. Those that an earlier import had brought stay."),
}
