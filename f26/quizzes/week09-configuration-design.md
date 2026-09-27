Quiz Title: Configuration Design Quiz
Quiz description: This is a graded quiz that must be done on your own. You are allowed to use the book from class, but no online resources, no notes from others, and no answers from others.

shuffle answers: true

GROUP
points per question: 10
pick: 10

1. What does configuration provide that a code change cannot when system behavior must change quickly?
a) A way to verify the change with unit tests before it ever reaches the production environment
b) A way to change behavior on every deployed copy of the software at exactly the same moment
*c) A low-overhead way to change functionality without an expensive rebuild and redeployment
d) A way to change behavior that is automatically reviewed and recorded by a version control system

2. How does the chapter say configuration changes typically differ from code changes?
*a) A single configuration option can dramatically change functionality, and it is often untested
b) Configuration changes can always be reverted at once, while code changes must be patched forward
c) Configuration changes pass through more reviewers, while code changes pass through only a few
d) A single configuration option affects only one machine, while a code change affects the fleet

3. What lesson does the chapter draw from the interface design of early airplanes?
a) Operators should be trained until they can use any interface, since skill always overcomes a bad design
b) Indicators should be duplicated, since a single failed instrument caused most of the early accidents
c) Controls should be automated away entirely, since human operators cannot be made reliable enough
*d) Confusing controls caused operator failures regardless of pilot skill, so usability drives reliability

4. What does the chapter mean by configuration philosophy, as opposed to configuration mechanics?
*a) Aspects such as structure, level of abstraction, and support for diverging use cases, independent of language
b) Aspects such as language design, deployment strategy, and interaction with other systems in the surrounding environment
c) Aspects such as the file format, the parser used to load it, and the editor tooling provided to the users
d) Aspects such as who owns each file, how versions are tracked, and how changes are logged for postmortems

5. What does the chapter describe as the ideal configuration?
a) A single file in a standard format that every system across the whole organization can share
*b) No configuration at all, with the system recognizing correct settings from its deployment or workload
c) A configuration that can be validated completely by automated unit tests before it is deployed
d) A complete set of tunables that lets an expert operator tune the system to perfection for their own deployment

6. How does the chapter contrast the infrastructure-centric and user-centric views of configuration?
a) The infrastructure-centric view puts configuration in code files, while the user-centric view puts it in a GUI wizard
b) The infrastructure-centric view is held by SREs, while the user-centric view is held by product managers
c) The infrastructure-centric view favors static defaults, while the user-centric view favors dynamic defaults
*d) The infrastructure-centric view treats more knobs as better, while the user-centric view treats them as a chore

7. What counterintuitive effect of limited configuration options does the chapter report?
a) Limited options make the software slower, since it cannot be tuned to each deployment's hardware
*b) Limited options can lead to better adoption, since the software mostly works out of the box
c) Limited options increase support load, since users cannot fix their own problems without help
d) Limited options push users toward code changes, since configuration cannot express their needs

8. In the tea analogy, what advantage does the chapter give for letting users describe high-level goals rather than exact steps?
a) The user gets a drink closer to perfection, since every detail of the process is under their control
b) The system can reject impossible requests, since it knows the full process before it starts
*c) The system can evolve over time and improve how it implements those goals on the user's behalf
d) The system needs no defaults at all, since the user has already specified every step of the process

9. What distinguishes a mandatory configuration question from an optional one?
*a) A mandatory question must be answered for the configuration to provide any functionality at all
b) A mandatory question must be answered by a system administrator rather than by an ordinary user
c) A mandatory question has no safe default value that could ever be determined dynamically at runtime
d) A mandatory question is asked during initial setup, while an optional one is asked during incidents

10. What does the chapter call the easiest path to reducing mandatory questions?
a) Removing the feature that the question controls until users demonstrate a real need for it
b) Splitting each mandatory question into several optional questions with a narrower scope each
c) Moving the question into a separate power-user configuration file that most ordinary users never need to open
*d) Converting them to optional questions by providing default answers that apply safely to most users

11. Which of the following is an example of a dynamic default from the chapter?
a) Running every execution in dry-run mode unless the user explicitly turns dry-run off
*b) Deploying as many computation threads as the container has execution cores available
c) Charging the user who submitted the configuration for every operation that it triggers
d) Steeping the tea for five minutes unless the user specifies a different steeping duration

12. What does the chapter suggest when a significant portion of users report problems with a dynamic default?
*a) Improve the decision logic broadly, since it likely no longer matches the current user base
b) Add a configuration knob so those users can override the default with their own chosen value
c) Document the default's decision logic more thoroughly so users can predict what it will do
d) Revert to a static default, since dynamic defaults have proven too unpredictable for the users

13. The chapter uses organ donor registration rates to illustrate what point?
a) That mandatory questions get better answers than optional ones because people must think
b) That people override defaults whenever the default conflicts with their actual preference
*c) That simply selecting a default has a profound impact on outcomes across a whole system
d) That opt-in and opt-out designs produce nearly identical results when the choice is explained

14. How does the chapter recommend accommodating power users without burdening everyone else?
a) By settling on the lowest common denominator of what regular users and power users require
b) By shipping a separate advanced version of the software for the power users to install
c) By requiring all users to specify configuration in low-level terms so no use case is excluded
*d) By treating power-user settings as optional overrides of a high-level default behavior

15. What quantity does the chapter suggest optimizing when choosing between configuration design alternatives?
a) The number of configuration options that a brand-new user must learn before their first use of the system
*b) The sum of hours spent configuring across the organization, including decision paralysis and corrections
c) The number of lines in the generated static configuration data for the most common use case
d) The time it takes an expert user to express the most complex configuration the system supports

16. What does it likely mean if more than a small subset of users need a complex configuration?
*a) The common use cases were identified incorrectly and the product assumptions need revisiting
b) The configuration language is too weak and should be replaced by a general-purpose language
c) The system needs more dynamic defaults so that the complexity is hidden from those users
d) The users need more training, since the complex configuration is inherent to the problem domain

17. What is the chapter's answer to whether configuration is code or data?
a) Configuration should be pure data, since code inside configuration cannot be validated
b) Configuration should be code, since data formats cannot express diverging use cases
c) Configuration should be whichever format the organization already uses, since the choice is irrelevant
*d) Have both code and data, but keep them separate, with infrastructure operating on static data

18. Why does the chapter recommend that system infrastructure operate on plain static data such as JSON or YAML?
a) Because static data files are smaller and load faster than a compiled configuration language would
b) Because static data cannot contain errors, unlike configuration written in a high-level language
*c) Because the data can feed APIs for stacking systems and automation, and be analyzed with queries
d) Because static data is easier for users to write by hand than a domain-specific language is

19. What does semantic validation catch that syntax validation does not?
a) Missing closing brackets or misindented blocks in a whitespace-oriented configuration file such as YAML
*b) A valid-looking configuration that references a nonexistent directory or asks for far too much RAM
c) Deprecated options that have been renamed in a newer version of the configuration language
d) A configuration file that was committed by someone who is not the owner of its directory

20. Which benefit does the chapter attribute to an automatic syntax formatter?
*a) It minimizes unimportant formatting discussions and can make automatic editing easier
b) It catches references to nonexistent resources before the configuration is committed
c) It records who changed each line of the configuration so postmortems can trace the change
d) It compiles the high-level configuration language into the static data the system consumes

21. What does the chapter say about versioning configuration that is ingested through a web UI or remote API?
a) It is unnecessary, because the UI or API already validates each change before applying it
b) It is impossible, because such configuration has no file representation to check in anywhere
*c) It is equally important as versioning configuration files checked into Subversion or Git
d) It is optional, because such configuration rarely affects critical production systems directly

22. Which three properties does the chapter say a configuration change must have to be safe?
a) Syntax validation, semantic validation, and a clear owner for the changed configuration file
b) Peer review, a passing unit test suite, and a scheduled maintenance window for the change
c) A dry run, a signed approval from the owning team, and a notification to every affected party
*d) Gradual deployment, the ability to roll back, and an automatic rollback or stop if operator control is lost

23. Why does the chapter prefer rolling back an offending configuration over patching it with a temporary fix?
a) Rolling back is the only kind of change that does not need to be pushed out gradually
*b) There is inherently lower confidence that a patch will improve things, so rollback mitigates faster
c) Rolling back does not need to be logged, so it saves precious time during the incident
d) Rolling back restores the data set as well as the configuration, while a patch does not

24. Why is configuration that references data on a network filesystem a problem, according to the chapter?
a) It cannot be checked into version control, so no one can tell who changed the referenced data
b) It cannot be validated semantically, since the validator cannot reach the shared filesystem
*c) It is not hermetic, since the external data can change, which makes it very hard to roll back
d) It cannot be pushed gradually, since every replica reads the same shared file at the same time

END_GROUP
