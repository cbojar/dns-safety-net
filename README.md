# dns-safety-net

Query DNS to get IP addresses for given host names. Output in hosts file format so that they can be used in case DNS
goes down. This is most useful if run regularly (once a day) to generate a back-up to certain critical hosts in the
event of a DNS outage. Ideal for search engines, news sites, social media sites, etc.

* [X] Fetch IP addresses for a single given host name
* [X] Output in hosts file format
* [X] Accept multiple host names from the command line
* [X] Add option specifying an output file
* [X] Add option specifying append or overwrite output file
* [ ] Accept host names from stdin
* [ ] Accept host names from file
* [ ] Allow specifying a header, default to the system hosts file
