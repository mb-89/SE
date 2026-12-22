"""line.vcf: the emergency line as a contact for the phone."""
# serves: D8, R22
from . import source


def write(site, out, today):
    source.put(out, "line.vcf", "\r\n".join(["BEGIN:VCARD", "VERSION:3.0", "FN:Handbook emergency line",
                                             "TEL;TYPE=WORK:+49-800-5550100", "END:VCARD", ""]))
