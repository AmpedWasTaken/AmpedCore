<screen name="home" version="3">
    <panel title="AMPEDCORE / WORKSPACE">
        <text>Project: {{project.active}}</text>
        <grid columns="2" gap="1" collapse-below="40">
            <button label="Dashboard" action="nav.home"/>
            <button label="Modules" action="nav.modules"/>
            <button label="Projects" action="nav.projects"/>
            <button label="Jobs" action="nav.jobs"/>
            <button label="History" action="nav.history"/>
            <button label="Plugins" action="nav.plugins"/>
            <button label="Commands" action="palette.open"/>
            <button label="Quit" action="app.quit"/>
        </grid>
    </panel>
    <if field="palette.open" equals="yes">
        <panel title="Command palette">
            <text>Search: {{palette.query}}</text>
            <text>{{palette.matches}}</text>
            <row gap="1">
                <button label="Apply" action="palette.apply"/>
                <button label="Close" action="palette.close"/>
            </row>
            <text>Type to search | Tab next | Ctrl+R history | Esc close</text>
        </panel>
    </if>
    <panel title="{{page.title}}">
        <text>{{page.body}}</text>
        <if field="page.select" equals="yes">
            <row gap="1">
                <button label="Previous" action="select.prev"/>
                <button label="Next" action="select.next"/>
                <button label="{{select.label}}" action="select.apply"/>
            </row>
        </if>
        <if field="page.jobs" equals="yes">
            <button label="Cancel latest job" action="job.cancel"/>
            <button label="Retry saving" action="job.flush"/>
        </if>
        <if field="page.history" equals="yes">
            <button label="Refresh history" action="nav.history"/>
        </if>
    </panel>
    <panel title="Activity">
        <text>{{status}}</text>
    </panel>
    <text>1 Home | 2 Modules | 3 Projects | 4 Jobs | 5 History | 6 Plugins | Ctrl+P Commands | Tab Select | Enter Apply</text>
</screen>
