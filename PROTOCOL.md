The embedded protocol.pb is a serialized FileDescriptorProto for protocol.proto
from [ms-api 0.11.252](https://pypi.org/project/ms-api/0.11.252/), declared MIT by
its maintainer. It is the same schema used by the Python paifu implementation.
It can be regenerated with the installed Python package using:

    python -c 'from ms import protocol_pb2 as p; from pathlib import Path; Path("protocol.pb").write_bytes(p.DESCRIPTOR.serialized_pb)'

JP login parameters follow the published
[Japanese client implementation](https://github.com/4n3u/majsoul-monthTicket-auto/blob/main/src/index.js).
