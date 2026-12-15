package sigvard

// TopicPattern is a published topic's pattern, such as "run:{id}:status". Each {name} is filled with an id (a GUID is
// written as 32 hex digits, no dashes). A topic carried by two hubs under one name has the hub after '#'
// ("org:{org}:notices#billing"); the topic sent to the hub stops before it. LiveTopics lists them all.
type TopicPattern string
