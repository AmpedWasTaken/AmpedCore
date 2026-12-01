<screen name="home" version="3">
    <panel title="AMPEDCORE / WORKSPACE">
        <text>MODULAR SECURITY FRAMEWORK | DEVELOPMENT BUILD</text>
        <row gap="1">
            <button label="Dashboard" action="nav.home"/>
            <button label="Modules" action="nav.modules"/>
            <button label="Projects" action="nav.projects"/>
            <button label="Quit" action="app.quit"/>
        </row>
    </panel>
    <panel title="{{page.title}}">
        <text>{{page.body}}</text>
        <if field="page.modules" equals="yes">
            <button label="Run local doctor" action="module.doctor"/>
        </if>
    </panel>
    <panel title="Activity">
        <text>{{status}}</text>
    </panel>
    <text>1 Dashboard | 2 Modules | 3 Projects | R Doctor | Q Quit</text>
</screen>
