local project = import 'brewkit/project.libsonnet';

local appIDs = [
    'order',
];

local proto = [
    'api/client/testinternal/testinternal.proto',
];

project.project(appIDs, proto)