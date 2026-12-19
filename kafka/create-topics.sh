#!/bin/sh
# Creates the Kafka topics of the stack. Run by the kafka-init service of docker-compose.yml,
# at every start: --if-not-exists makes it a no-op for the topics that already exist.
set -eu

BOOTSTRAP_SERVER="${BOOTSTRAP_SERVER:-kafka:19092}"

# create_topic <name> <partitions>
# Replication factor 1: the stack has a single broker.
create_topic() {
  /opt/kafka/bin/kafka-topics.sh --bootstrap-server "$BOOTSTRAP_SERVER" \
    --create --if-not-exists \
    --topic "$1" --partitions "$2" --replication-factor 1
}

# Events of the users service (creation, update...), keyed by user id.
create_topic users.events 3

echo "Topics:"
/opt/kafka/bin/kafka-topics.sh --bootstrap-server "$BOOTSTRAP_SERVER" --list
